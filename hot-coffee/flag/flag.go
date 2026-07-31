package flag

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	Address *string
	Dir     *string
)

// List of restricted directory names and paths
var restrictedDirs = []string{"go.mod", "flag", "internal", "cmd", "models", "hot-coffee", "/home", "/home/student", "home", "home/student", "internal/dal", "internal/handler", "internal/service"}

// MyFlags validates user input for restricted directory paths and initializes flag values
func MyFlags() error {
	Address = flag.String("port", "8080", "HTTP network address")
	Dir = flag.String("dir", "data", "base dir")
	flag.Usage = usage
	flag.Parse()

	cleanedDir := filepath.Clean(*Dir)

	// Check for restricted directory names
	for _, res := range restrictedDirs {
		if strings.Contains(cleanedDir, res) {
			return fmt.Errorf("'%s' contains a restricted path and cannot be used as the base", *Dir)
		}
	}

	// Check for relative paths and root directory
	if strings.HasPrefix(cleanedDir, ".") || strings.Contains(cleanedDir, "..") || cleanedDir == "/" {
		return fmt.Errorf("'%s' is an invalid or restricted path and cannot be used", *Dir)
	}

	// Prevent the use of directory paths that resolve to restricted locations
	if cleanedDir == filepath.FromSlash("triple-s") {
		return fmt.Errorf("'%s' is a restricted directory and cannot be used as the base", *Dir)
	}

	// Check if the directory already exists as a file, which would prevent creation
	dirInfo, err := os.Stat(cleanedDir)
	if err == nil && !dirInfo.IsDir() {
		return fmt.Errorf("'%s' exists as a file and cannot be used as a directory", *Dir)
	}

	return nil
}

func usage() {
	fmt.Println(`Coffee Shop Management System

	Usage:
	  hot-coffee [--port <N>] [--dir <S>] 
	  hot-coffee --help
	
	Options:
	  --help       Show this screen.
	  --port N     Port number.
	  --dir S      Path to the data directory.`)
}
