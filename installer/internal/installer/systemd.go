package installer

import (
	"os/exec"
	"strings"
)

// Ayudantes para systemd del usuario (systemctl --user).

func userctl(args ...string) error {
	return exec.Command("systemctl", append([]string{"--user"}, args...)...).Run()
}

func userctlOutput(args ...string) string {
	output, _ := exec.Command("systemctl", append([]string{"--user"}, args...)...).Output()
	return strings.TrimSpace(string(output))
}

func unitActive(unit string) bool { return userctl("is-active", "--quiet", unit) == nil }

func unitEnabled(unit string) bool { return userctl("is-enabled", "--quiet", unit) == nil }

// unitProperty lee una propiedad de una unidad (MainPID, NRestarts…).
func unitProperty(unit, property string) string {
	return userctlOutput("show", "-p", property, "--value", unit)
}
