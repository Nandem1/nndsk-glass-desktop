-- Ayudantes compartidos por los módulos de atajos.
local common = {}

-- Teclas numéricas por posición física (keycode): funcionan igual en
-- distribuciones como AZERTY, donde la fila superior escribe símbolos.
function common.digit(n)
    return "code:" .. (n == 0 and 19 or 9 + n)
end

-- Reemplaza un atajo: lo quita (si otro módulo ya lo definió) y lo define.
function common.replace(key, action, options)
    hl.unbind(key)
    hl.bind(key, action, options or {})
end

-- Acción que llama por IPC a una función del shell (Quickshell).
function common.shell(target, method)
    return hl.dsp.exec_cmd([=[exec quickshell --path "${XDG_CONFIG_HOME:-$HOME/.config}/quickshell/minimal-desktop" ipc call ]=]
        .. target .. " " .. method)
end

return common
