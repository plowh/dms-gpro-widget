package main

import (
	"fmt"
	"logitech-waybar-widget/internal/battery"
)

func main() {
	percentage, err := battery.GetPercentage()
	if err != nil {
		fmt.Println("Battery retrieval error:", err)
		return
	}
	fmt.Println(percentage)
}
