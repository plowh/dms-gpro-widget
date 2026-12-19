package battery

import (
	"fmt"
	"os/exec"
	"strings"
)

func GetPercentage() (string, error) {
	out, err := exec.Command("upower", "-d").Output()
	if err != nil {
		return "", fmt.Errorf("battery retrieval error: %w", err)
	}
	for _, device := range strings.Split(string(out), "Device:") {
		if !strings.Contains(device, "Logitech G Pro") {
			continue
		}
		for _, line := range strings.Split(device, "\n") {
			if strings.Contains(line, "percentage:") && !strings.Contains(line, "should be ignored") {
				return strings.Fields(line)[1], nil
			}
		}
	}
	return "", fmt.Errorf("battery percentage not found")
}
