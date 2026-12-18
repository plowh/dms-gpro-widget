package main

import (
	"flag"
	"fmt"
	"os"

	"logitech-waybar-widget/internal/battery"
)

func main() {
	device := flag.String("device", "mouse_hidpp_battery_0", "UPower device name")
	flag.Parse()

	pct, err := battery.GetPercentage(*device)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(pct)
}
