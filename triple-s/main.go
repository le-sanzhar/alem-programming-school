package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"triple-s/actions/buckets"
	"triple-s/actions/objects"
)

func main() {
	// Define flags for port and directory
	portFlag := flag.String("port", "8080", "HTTP network port")
	dirFlag := flag.String("dir", "./data", "Base directory for server data")
	flag.Parse()

	// Convert portFlag to an integer and validate it
	port, err := strconv.Atoi(*portFlag)
	if err != nil || port < 1 {
		port = 8080 // Default to port 8080 if invalid or less than 1
		fmt.Println("Invalid or zero port specified. Defaulting to port 8080")
	}

	// Assign the validated base directory
	baseDir := *dirFlag
	// Create base directory if it does not exist
	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		if err := os.Mkdir(baseDir, os.ModePerm); err != nil {
			log.Fatalf("Failed to create base directory '%s': %v\n", baseDir, err)
		}
	}

	// Create a new request multiplexer
	mux := http.NewServeMux()

	mux.Handle("/", &buckets.BucketHandler{BaseDir: baseDir})
	mux.Handle("/{bucket}", &buckets.BucketHandler{BaseDir: baseDir})
	mux.Handle("/{bucket}/", &buckets.BucketHandler{BaseDir: baseDir})
	mux.Handle("/{bucket}/{object}", &objects.ObjectHandler{BaseDir: baseDir})
	mux.Handle("/{bucket}/{object}/", &objects.ObjectHandler{BaseDir: baseDir})

	serverAddress := ":" + strconv.Itoa(port)
	fmt.Printf("Listening server on port %s\n", serverAddress)
	if err := http.ListenAndServe(serverAddress, mux); err != nil {
		log.Fatalf("Server failed to start: %v\n", err)
	}
}
