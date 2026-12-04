-- Load after the stock binds when the new shell takes over.
hl.unbind("Print")
hl.unbind("SUPER + Print")
hl.unbind("SHIFT + Print")
hl.bind("Print", hl.dsp.exec_cmd([=[exec "$HOME/.local/bin/nndsk-screenshot" region]=]), { description = "Capturas: Región" })
hl.bind("SUPER + Print", hl.dsp.exec_cmd([=[exec "$HOME/.local/bin/nndsk-screenshot" monitor]=]), { description = "Capturas: Pantalla" })
hl.bind("SHIFT + Print", hl.dsp.exec_cmd([=[exec "$HOME/.local/bin/nndsk-screenshot" window]=]), { description = "Capturas: Ventana (clic en ella)" })
