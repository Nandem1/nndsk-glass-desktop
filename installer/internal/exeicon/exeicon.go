// Package exeicon saca el icono de un ejecutable de Windows (.exe, .dll) y lo
// devuelve como PNG. Los programas de Wine no instalan su icono en el tema, pero
// lo llevan dentro, en el recurso RT_GROUP_ICON de la sección .rsrc del PE.
package exeicon

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sort"
)

const (
	typeIcon      = 3
	typeGroupIcon = 14
)

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// Extract devuelve el icono principal del ejecutable en path, como PNG.
func Extract(path string) ([]byte, error) {
	file, err := pe.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var directory pe.DataDirectory
	switch header := file.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		directory = header.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_RESOURCE]
	case *pe.OptionalHeader64:
		directory = header.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_RESOURCE]
	default:
		return nil, errors.New("no es un ejecutable de Windows")
	}
	if directory.VirtualAddress == 0 {
		return nil, errors.New("el ejecutable no tiene recursos")
	}
	for _, section := range file.Sections {
		if directory.VirtualAddress >= section.VirtualAddress &&
			directory.VirtualAddress < section.VirtualAddress+max(section.VirtualSize, section.Size) {
			data, err := section.Data()
			if err != nil {
				return nil, err
			}
			return fromResources(data, section.VirtualAddress, directory.VirtualAddress-section.VirtualAddress)
		}
	}
	return nil, errors.New("no se encontró la sección de recursos")
}

// resources recorre el árbol de recursos de una sección (tipo → nombre → idioma).
type resources struct {
	data       []byte
	sectionRVA uint32 // dirección virtual de la sección: los datos usan RVA
}

type entry struct {
	id       uint32
	offset   uint32
	isDir    bool
	isString bool
}

func (r resources) entries(offset uint32) ([]entry, error) {
	if int(offset)+16 > len(r.data) {
		return nil, errors.New("directorio de recursos fuera de la sección")
	}
	named := int(binary.LittleEndian.Uint16(r.data[offset+12:]))
	ids := int(binary.LittleEndian.Uint16(r.data[offset+14:]))
	if int(offset)+16+8*(named+ids) > len(r.data) {
		return nil, errors.New("directorio de recursos truncado")
	}
	out := make([]entry, 0, named+ids)
	for i := 0; i < named+ids; i++ {
		position := int(offset) + 16 + 8*i
		name := binary.LittleEndian.Uint32(r.data[position:])
		target := binary.LittleEndian.Uint32(r.data[position+4:])
		out = append(out, entry{id: name & 0x7fffffff, isString: name&0x80000000 != 0,
			offset: target & 0x7fffffff, isDir: target&0x80000000 != 0})
	}
	return out, nil
}

// leaf baja por el primer elemento de cada nivel hasta los datos.
func (r resources) leaf(e entry) ([]byte, error) {
	for depth := 0; e.isDir; depth++ {
		if depth > 4 {
			return nil, errors.New("árbol de recursos demasiado profundo")
		}
		children, err := r.entries(e.offset)
		if err != nil || len(children) == 0 {
			return nil, errors.New("recurso vacío")
		}
		e = children[0]
	}
	if int(e.offset)+8 > len(r.data) {
		return nil, errors.New("entrada de datos fuera de la sección")
	}
	rva := binary.LittleEndian.Uint32(r.data[e.offset:])
	size := binary.LittleEndian.Uint32(r.data[e.offset+4:])
	if rva < r.sectionRVA || uint64(rva-r.sectionRVA)+uint64(size) > uint64(len(r.data)) {
		return nil, errors.New("recurso fuera de la sección")
	}
	return r.data[rva-r.sectionRVA : rva-r.sectionRVA+size], nil
}

// ofType da los recursos de un tipo, por identificador numérico ascendente.
func (r resources) ofType(root uint32, kind uint32) ([]entry, error) {
	types, err := r.entries(root)
	if err != nil {
		return nil, err
	}
	for _, t := range types {
		if !t.isString && t.id == kind && t.isDir {
			items, err := r.entries(t.offset)
			if err != nil {
				return nil, err
			}
			numeric := items[:0:0]
			for _, item := range items {
				if !item.isString {
					numeric = append(numeric, item)
				}
			}
			sort.Slice(numeric, func(a, b int) bool { return numeric[a].id < numeric[b].id })
			return numeric, nil
		}
	}
	return nil, fmt.Errorf("sin recursos de tipo %d", kind)
}

func fromResources(data []byte, sectionRVA, root uint32) ([]byte, error) {
	r := resources{data: data, sectionRVA: sectionRVA}
	groups, err := r.ofType(root, typeGroupIcon)
	if err != nil || len(groups) == 0 {
		return nil, errors.New("el ejecutable no tiene icono")
	}
	// Windows usa como icono del programa el primer grupo, el de menor id.
	group, err := r.leaf(groups[0])
	if err != nil {
		return nil, err
	}
	if len(group) < 6 {
		return nil, errors.New("grupo de iconos truncado")
	}
	count := int(binary.LittleEndian.Uint16(group[4:]))
	type candidate struct {
		size, bits int
		id         uint32
	}
	var candidates []candidate
	for i := 0; i < count && 6+14*(i+1) <= len(group); i++ {
		e := group[6+14*i:]
		size := int(e[0])
		if size == 0 {
			size = 256
		}
		candidates = append(candidates, candidate{size, int(binary.LittleEndian.Uint16(e[6:])), uint32(binary.LittleEndian.Uint16(e[12:]))})
	}
	// El más grande primero; a igual tamaño, más bits de color.
	sort.Slice(candidates, func(a, b int) bool {
		if candidates[a].size != candidates[b].size {
			return candidates[a].size > candidates[b].size
		}
		return candidates[a].bits > candidates[b].bits
	})
	icons, err := r.ofType(root, typeIcon)
	if err != nil {
		return nil, err
	}
	for _, c := range candidates {
		for _, icon := range icons {
			if icon.id != c.id {
				continue
			}
			payload, err := r.leaf(icon)
			if err != nil {
				continue
			}
			if bytes.HasPrefix(payload, pngSignature) {
				return payload, nil
			}
			if image, err := decodeDIB(payload); err == nil {
				var out bytes.Buffer
				if err := png.Encode(&out, image); err == nil {
					return out.Bytes(), nil
				}
			}
		}
	}
	return nil, errors.New("ningún icono del ejecutable tiene un formato conocido")
}

// decodeDIB lee un icono en formato BMP sin cabecera de archivo: 32 o 24 bits,
// filas de abajo arriba, seguido de la máscara AND de 1 bit.
func decodeDIB(data []byte) (image.Image, error) {
	if len(data) < 40 || binary.LittleEndian.Uint32(data) < 40 {
		return nil, errors.New("cabecera BMP no válida")
	}
	headerSize := int(binary.LittleEndian.Uint32(data))
	width := int(int32(binary.LittleEndian.Uint32(data[4:])))
	height := int(int32(binary.LittleEndian.Uint32(data[8:]))) / 2 // alto del icono + máscara
	bits := int(binary.LittleEndian.Uint16(data[14:]))
	compression := binary.LittleEndian.Uint32(data[16:])
	if width <= 0 || width > 1024 || height <= 0 || height > 1024 || compression != 0 || (bits != 32 && bits != 24) {
		return nil, errors.New("formato de icono no admitido")
	}
	bytesPerPixel := bits / 8
	rowSize := (width*bits + 31) / 32 * 4
	maskRow := (width + 31) / 32 * 4
	pixels := data[headerSize:]
	if len(pixels) < rowSize*height {
		return nil, errors.New("datos de icono truncados")
	}
	hasMask := len(pixels) >= rowSize*height+maskRow*height
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	anyAlpha := false
	for y := 0; y < height; y++ {
		row := pixels[rowSize*(height-1-y):]
		for x := 0; x < width; x++ {
			p := row[x*bytesPerPixel:]
			alpha := uint8(255)
			if bits == 32 {
				alpha = p[3]
				anyAlpha = anyAlpha || alpha != 0
			}
			out.SetNRGBA(x, y, color.NRGBA{R: p[2], G: p[1], B: p[0], A: alpha})
		}
	}
	// Sin canal alfa útil (24 bits, o 32 con todo en cero), manda la máscara AND.
	if !anyAlpha {
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				transparent := false
				if hasMask {
					mask := pixels[rowSize*height+maskRow*(height-1-y):]
					transparent = mask[x/8]&(0x80>>(uint(x)%8)) != 0
				}
				c := out.NRGBAAt(x, y)
				if transparent {
					c.A = 0
				} else {
					c.A = 255
				}
				out.SetNRGBA(x, y, c)
			}
		}
	}
	return out, nil
}
