package battery

import (
	"fmt"
	"os/exec"
	"strings"
)

func GetPercentage() (string, error) {
	command := exec.Command("upower", "-i", "/org/freedesktop/UPower/devices/mouse_hidpp_battery_0")

	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("batter retrieval error: %w", err)
	}

	lines := strings.Split(string(output), "\n")

	var trimmed string
	for _, line := range lines {
		if strings.Contains(line, "percentage:") {
			parts := strings.Fields(line)
			trimmed = strings.Join(parts, "")
			trimmed = strings.TrimPrefix(trimmed, "percentage:")
			break
		}
	}

	if trimmed == "" {
		return "", fmt.Errorf("battery percentage not found")
	}

	return trimmed, nil
}
