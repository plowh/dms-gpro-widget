package battery

import (
	"fmt"
	"os/exec"
	"strings"
)

func Parse(output string) (string, error) {
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "percentage:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return fields[1], nil
			}
		}
	}
	return "", fmt.Errorf("battery percentage not found")
}

func GetPercentage(device string) (string, error) {
	path := "/org/freedesktop/UPower/devices/" + device
	out, err := exec.Command("upower", "-i", path).Output()
	if err != nil {
		return "", fmt.Errorf("battery retrieval error: %w", err)
	}
	return Parse(string(out))
}
