-- Load after the stock binds when the new shell takes over.
hl.unbind("Print")
hl.unbind("SUPER + Print")
hl.bind("Print", hl.dsp.exec_cmd([=[exec "$HOME/.local/bin/nndsk-screenshot" region]=]))
hl.bind("SUPER + Print", hl.dsp.exec_cmd([=[exec "$HOME/.local/bin/nndsk-screenshot" monitor]=]))
