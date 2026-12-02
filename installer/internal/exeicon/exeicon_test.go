package exeicon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// builder arma una sección .rsrc sintética: tipo → id → idioma → datos.
type builder struct {
	rva  uint32
	root map[uint32]map[uint32][]byte // tipo → id → carga
}

func (b *builder) build() []byte {
	// Disposición: directorios primero, luego entradas de datos, luego cargas.
	type node struct {
		offset uint32
		bytes  []byte
	}
	put32 := func(buf []byte, at int, v uint32) { binary.LittleEndian.PutUint32(buf[at:], v) }
	put16 := func(buf []byte, at int, v uint16) { binary.LittleEndian.PutUint16(buf[at:], v) }
	dir := func(ids []uint32, targets []uint32, dirFlags []bool) []byte {
		buf := make([]byte, 16+8*len(ids))
		put16(buf, 14, uint16(len(ids)))
		for i, id := range ids {
			put32(buf, 16+8*i, id)
			t := targets[i]
			if dirFlags[i] {
				t |= 0x80000000
			}
			put32(buf, 16+8*i+4, t)
		}
		return buf
	}
	var types, ids []uint32
	for t := range b.root {
		types = append(types, t)
	}
	// orden estable
	for i := range types {
		for j := i + 1; j < len(types); j++ {
			if types[j] < types[i] {
				types[i], types[j] = types[j], types[i]
			}
		}
	}
	_ = ids
	// Primera pasada: tamaños. Root = 16+8*len(types); cada tipo = 16+8*n ids;
	// cada id = 16+8 (un idioma); cada entrada de datos = 16.
	offset := uint32(16 + 8*len(types))
	typeOffsets := map[uint32]uint32{}
	for _, t := range types {
		typeOffsets[t] = offset
		offset += uint32(16 + 8*len(b.root[t]))
	}
	idOffsets := map[[2]uint32]uint32{}
	sortedIDs := func(t uint32) []uint32 {
		var out []uint32
		for id := range b.root[t] {
			out = append(out, id)
		}
		for i := range out {
			for j := i + 1; j < len(out); j++ {
				if out[j] < out[i] {
					out[i], out[j] = out[j], out[i]
				}
			}
		}
		return out
	}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			idOffsets[[2]uint32{t, id}] = offset
			offset += 16 + 8
		}
	}
	dataEntryOffsets := map[[2]uint32]uint32{}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			dataEntryOffsets[[2]uint32{t, id}] = offset
			offset += 16
		}
	}
	payloadOffset := map[[2]uint32]uint32{}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			payloadOffset[[2]uint32{t, id}] = offset
			offset += uint32(len(b.root[t][id]))
		}
	}
	out := make([]byte, 0, offset)
	rootTargets := []uint32{}
	flags := []bool{}
	for _, t := range types {
		rootTargets = append(rootTargets, typeOffsets[t])
		flags = append(flags, true)
	}
	out = append(out, dir(types, rootTargets, flags)...)
	for _, t := range types {
		var targets []uint32
		var f []bool
		for _, id := range sortedIDs(t) {
			targets = append(targets, idOffsets[[2]uint32{t, id}])
			f = append(f, true)
		}
		out = append(out, dir(sortedIDs(t), targets, f)...)
	}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			out = append(out, dir([]uint32{0x0409}, []uint32{dataEntryOffsets[[2]uint32{t, id}]}, []bool{false})...)
		}
	}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			entry := make([]byte, 16)
			put32(entry, 0, b.rva+payloadOffset[[2]uint32{t, id}])
			put32(entry, 4, uint32(len(b.root[t][id])))
			out = append(out, entry...)
		}
	}
	for _, t := range types {
		for _, id := range sortedIDs(t) {
			out = append(out, b.root[t][id]...)
		}
	}
	return out
}

// groupIcon: un directorio de iconos con las entradas dadas.
func groupIcon(entries ...[4]uint32) []byte { // {tamaño, bits, id, bytes}
	buf := make([]byte, 6+14*len(entries))
	binary.LittleEndian.PutUint16(buf[2:], 1)
	binary.LittleEndian.PutUint16(buf[4:], uint16(len(entries)))
	for i, e := range entries {
		at := 6 + 14*i
		buf[at] = byte(e[0]) // 256 se guarda como 0
		binary.LittleEndian.PutUint16(buf[at+6:], uint16(e[1]))
		binary.LittleEndian.PutUint32(buf[at+8:], e[3])
		binary.LittleEndian.PutUint16(buf[at+12:], uint16(e[2]))
	}
	return buf
}

func pngBytes(t *testing.T, c color.NRGBA, size int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// dib32 es un icono BMP de 32 bits: la fila de abajo es de color `bottom` y la de arriba `top`.
func dib32(size int, top, bottom color.NRGBA) []byte {
	header := make([]byte, 40)
	binary.LittleEndian.PutUint32(header, 40)
	binary.LittleEndian.PutUint32(header[4:], uint32(size))
	binary.LittleEndian.PutUint32(header[8:], uint32(size*2))
	binary.LittleEndian.PutUint16(header[12:], 1)
	binary.LittleEndian.PutUint16(header[14:], 32)
	pixels := make([]byte, 4*size*size)
	for row := 0; row < size; row++ { // row 0 = fila de abajo (BMP va de abajo arriba)
		c := bottom
		if row >= size/2 {
			c = top
		}
		for x := 0; x < size; x++ {
			copy(pixels[4*(row*size+x):], []byte{c.B, c.G, c.R, c.A})
		}
	}
	mask := make([]byte, ((size+31)/32*4)*size)
	return append(append(header, pixels...), mask...)
}

func TestPrefersLargestPNG(t *testing.T) {
	small := dib32(16, color.NRGBA{255, 0, 0, 255}, color.NRGBA{255, 0, 0, 255})
	big := pngBytes(t, color.NRGBA{0, 128, 255, 255}, 64)
	b := &builder{rva: 0x4000, root: map[uint32]map[uint32][]byte{
		typeGroupIcon: {1: groupIcon([4]uint32{16, 32, 1, uint32(len(small))}, [4]uint32{64, 32, 2, uint32(len(big))})},
		typeIcon:      {1: small, 2: big},
	}}
	data, err := fromResources(b.build(), 0x4000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, big) {
		t.Errorf("no eligió el PNG más grande (%d bytes, se esperaban %d)", len(data), len(big))
	}
}

func TestDecodesBMPIconsWithTheRightOrientation(t *testing.T) {
	top, bottom := color.NRGBA{10, 200, 30, 255}, color.NRGBA{220, 40, 50, 255}
	dib := dib32(8, top, bottom)
	b := &builder{rva: 0x1000, root: map[uint32]map[uint32][]byte{
		typeGroupIcon: {5: groupIcon([4]uint32{8, 32, 9, uint32(len(dib))})},
		typeIcon:      {9: dib},
	}}
	data, err := fromResources(b.build(), 0x1000, 0)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 8 || img.Bounds().Dy() != 8 {
		t.Fatalf("tamaño %v", img.Bounds())
	}
	if got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); got != top {
		t.Errorf("la fila de arriba es %v, se esperaba %v (BMP al revés)", got, top)
	}
	if got := color.NRGBAModel.Convert(img.At(0, 7)).(color.NRGBA); got != bottom {
		t.Errorf("la fila de abajo es %v, se esperaba %v", got, bottom)
	}
}

func TestUsesTheFirstGroupAndRejectsBrokenInput(t *testing.T) {
	first := pngBytes(t, color.NRGBA{1, 2, 3, 255}, 32)
	second := pngBytes(t, color.NRGBA{9, 9, 9, 255}, 32)
	b := &builder{rva: 0x2000, root: map[uint32]map[uint32][]byte{
		typeGroupIcon: {
			2: groupIcon([4]uint32{32, 32, 20, uint32(len(second))}),
			1: groupIcon([4]uint32{32, 32, 10, uint32(len(first))}),
		},
		typeIcon: {10: first, 20: second},
	}}
	data, err := fromResources(b.build(), 0x2000, 0)
	if err != nil || !bytes.Equal(data, first) {
		t.Errorf("no usó el grupo de menor id: err=%v", err)
	}
	for name, blob := range map[string][]byte{"vacío": nil, "basura": bytes.Repeat([]byte{0xff}, 64), "truncado": b.build()[:20]} {
		if _, err := fromResources(blob, 0x2000, 0); err == nil {
			t.Errorf("%s: se esperaba un error", name)
		}
	}
}

func TestDIBLimits(t *testing.T) {
	if _, err := decodeDIB(make([]byte, 10)); err == nil {
		t.Error("aceptó una cabecera truncada")
	}
	huge := dib32(8, color.NRGBA{}, color.NRGBA{})
	binary.LittleEndian.PutUint32(huge[4:], 100000)
	if _, err := decodeDIB(huge); err == nil {
		t.Error("aceptó un icono de 100000 px")
	}
}

func TestHostPathIsCaseInsensitiveAndFollowsDrives(t *testing.T) {
	prefix := t.TempDir()
	programs := filepath.Join(prefix, "drive_c", "Program Files (x86)", "Battle.net")
	if err := os.MkdirAll(programs, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(programs, "Battle.net.exe")
	if err := os.WriteFile(exe, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Sin dosdevices, C: es drive_c; los nombres no distinguen mayúsculas.
	got, err := HostPath(prefix, `C:\PROGRAM FILES (X86)\battle.net\BATTLE.NET.EXE`)
	if err != nil || got != exe {
		t.Errorf("HostPath = %q, %v; se esperaba %q", got, err, exe)
	}
	// Con dosdevices, la unidad sigue su enlace.
	if err := os.MkdirAll(filepath.Join(prefix, "dosdevices"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(prefix, "drive_c"), filepath.Join(prefix, "dosdevices", "c:")); err != nil {
		t.Fatal(err)
	}
	if got, err := HostPath(prefix, `C:\Program Files (x86)\Battle.net\Battle.net.exe`); err != nil || got != exe {
		t.Errorf("con dosdevices: %q, %v", got, err)
	}
	for _, bad := range []string{`C:\..\..\etc\passwd`, `no-es-ruta`, `D:\algo.exe`, `C:\No\Existe.exe`} {
		if _, err := HostPath(prefix, bad); err == nil {
			t.Errorf("%q: se esperaba un error", bad)
		}
	}
}

func TestCachedExtractsOnceAndRemembersFailures(t *testing.T) {
	dir, cache := t.TempDir(), filepath.Join(t.TempDir(), "cache")
	if _, err := Cached(filepath.Join(dir, "no-existe.exe"), cache); err == nil {
		t.Error("aceptó un archivo que no existe")
	}
	broken := filepath.Join(dir, "roto.exe")
	if err := os.WriteFile(broken, []byte("esto no es un PE"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Cached(broken, cache); err == nil {
		t.Fatal("aceptó un archivo que no es un ejecutable")
	}
	markers, _ := filepath.Glob(filepath.Join(cache, "*.none"))
	if len(markers) != 1 {
		t.Errorf("no recordó el fallo: %v", markers)
	}
	// Cambiar el archivo cambia la clave: se vuelve a intentar.
	if err := os.WriteFile(broken, []byte("otro contenido, más largo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Cached(broken, cache); err == nil {
		t.Error("aceptó el archivo modificado")
	}
	if markers, _ = filepath.Glob(filepath.Join(cache, "*.none")); len(markers) != 2 {
		t.Errorf("la clave no incluye el tamaño: %v", markers)
	}
}
