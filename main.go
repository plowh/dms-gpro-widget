package main

import (
	"fmt"
	"os"

	"logitech-waybar-widget/internal/battery"
)

func main() {
	pct, err := battery.GetPercentage()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(pct)
}
