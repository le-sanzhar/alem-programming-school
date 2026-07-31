package assets

import (
	"flag"
	"fmt"
)

type Config struct {
	Help    bool
	Verbose bool
	DelayMs int
	File    string
}

func ParseFlags() Config {
	var config Config

	// Define flags
	flag.BoolVar(&config.Help, "help", false, "Show program capabilities and implemented flags")
	flag.BoolVar(&config.Verbose, "verbose", false, "Display verbose output including map size, ticks, speed, etc.")
	flag.IntVar(&config.DelayMs, "delay-ms", 2500, "Set the animation speed in milliseconds")
	flag.StringVar(&config.File, "file", "", "Path to the initial grid file")

	// Parse flags
	flag.Parse()

	// Handle --help flag
	if config.Help {
		fmt.Println("Usage: golang-game-of-life [options]")
		fmt.Println("Options:")
		fmt.Println("  --help        Show program capabilities and implemented flags")
		fmt.Println("  --verbose     Display verbose output including map size, ticks, speed, etc.")
		fmt.Println("  --delay-ms    Set the animation speed in milliseconds (default 2500)")
		fmt.Println("  --file        Path to the initial grid file")
	}

	return config
}
