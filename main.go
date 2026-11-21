package main

import (
	"fmt"
	"os/exec"
)

func main() {

	command := exec.Command("upower", "-i", "/org/freedesktop/UPower/devices/mouse_hidpp_battery_0")

	output, err := command.Output()
	if err != nil {
		fmt.Println("Battery retrieval error:", err)
	}

	fmt.Println(string(output))

}
