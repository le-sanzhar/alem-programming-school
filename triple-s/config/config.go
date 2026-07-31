package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

var (
	Address *string
	Dir     *string
)

func MyFlags() error {
	Address = flag.String("port", "8080", "HTTP network address")
	Dir = flag.String("dir", "data", "base dir")
	help := flag.Bool("help", false, "Help flag to print info")
	flag.Parse()
	port, err := strconv.Atoi(*Address)
	if err != nil || port > 65535 {
		return fmt.Errorf("'%s' is an invalid port number. Please specify a port between 1 and 65535", *Address)
	}
	// port, err := strconv.Atoi(*Address)
	// // if err != nil || port < 1 || port > 65535 {
	// // 	return fmt.Errorf("'%s' is an invalid port number. Please specify a port between 1 and 65535", *Address)
	// // }

	*Address = ":" + *Address

	cleanedDir := filepath.Clean(*Dir)
	if cleanedDir == "." || cleanedDir == "./" {
		return fmt.Errorf("'%s' is not allowed as a base directory; please specify an absolute path or another directory", *Dir)
	}
	if *help {
		PrintHelp()
		os.Exit(0)
	}
	return nil
}

func PrintHelp() {
	fmt.Println(`
	Simple Storage Service.
	
	**Usage:**
	triple-s [-port <N>] [-dir <S>]  
	triple-s --help

	**Options:**
	- --help     Show this screen.
	- --port N   Port number
	- --dir S    Path to the directory`)
}
