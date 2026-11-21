package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func main() {

	command := exec.Command("upower", "-i", "/org/freedesktop/UPower/devices/mouse_hidpp_battery_0")

	output, err := command.Output()
	if err != nil {
		fmt.Println("Battery retrieval error:", err)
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
	fmt.Println(string(trimmed))

}
