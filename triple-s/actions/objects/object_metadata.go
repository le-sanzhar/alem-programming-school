package objects

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"triple-s/utils"
)

// parseBucketAndObject extracts bucket and object names from the request path.
func parseBucketAndObject(path string) (string, string) {
	parts := strings.SplitN(strings.Trim(path, "/"), "/", 2)
	if len(parts) < 2 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// GetObjectMetadata retrieves the content type of an object from objects.csv in the specified bucket.
func GetObjectMetadata(baseDir, bucketName, objectKey string) (string, error) {
	objectFilePath := filepath.Join(baseDir, bucketName, "objects.csv")
	file, err := os.Open(objectFilePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read() // Skip header
	if err != nil {
		return "", err
	}

	records, err := reader.ReadAll()
	if err != nil {
		return "", err
	}

	// Find the object key in the CSV and return its content type
	for _, record := range records {
		if record[0] == objectKey {
			return record[2], nil // Content type is the third column in the CSV
		}
	}
	return "", fmt.Errorf("object not found")
}

// updateObjectMetadata adds or updates object metadata in objects.csv.
func updateObjectMetadata(bucketPath, objectKey string, metadata []string) error {
	metadataFile := filepath.Join(bucketPath, "objects.csv")
	records, err := utils.ReadCSVFile(metadataFile)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var updatedRecords [][]string
	found := false

	for _, record := range records {
		if record[0] == objectKey {
			updatedRecords = append(updatedRecords, metadata) // Update existing entry
			found = true
		} else {
			updatedRecords = append(updatedRecords, record)
		}
	}

	if !found {
		updatedRecords = append(updatedRecords, metadata) // Add new entry if object was not found
	}

	return utils.WriteCSVFile(metadataFile, updatedRecords)
}

// updateBucketLastModified updates the LastModifiedTime for a specific bucket in buckets.csv.
func updateBucketLastModified(baseDir, bucketName string, lastModified time.Time) error {
	csvPath := filepath.Join(baseDir, "buckets.csv")
	records, err := utils.ReadCSVFile(csvPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var updatedRecords [][]string
	for _, record := range records {
		if record[0] == bucketName {
			record[2] = lastModified.Format(time.RFC3339) // Update LastModifiedTime field
		}
		updatedRecords = append(updatedRecords, record)
	}

	return utils.WriteCSVFile(csvPath, updatedRecords)
}

// updateBucketMetadata modifies both the LastModifiedTime and status of a specific bucket in buckets.csv.
func updateBucketMetadata(baseDir, bucketName string, lastModified time.Time, status string) error {
	csvPath := filepath.Join(baseDir, "buckets.csv")
	records, err := utils.ReadCSVFile(csvPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var updatedRecords [][]string
	for _, record := range records {
		if record[0] == bucketName {
			record[2] = lastModified.Format(time.RFC3339) // Update LastModifiedTime
			record[3] = status                            // Update status
		}
		updatedRecords = append(updatedRecords, record)
	}

	return utils.WriteCSVFile(csvPath, updatedRecords)
}

// getContentType determines the MIME type based on the file extension.
func getContentType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".txt":
		return "text/plain"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream" // Default to binary type if unrecognized
	}
}

// removeObjectMetadata deletes an object's entry from objects.csv.
func removeObjectMetadata(bucketPath, objectKey string) error {
	metadataFile := filepath.Join(bucketPath, "objects.csv")
	records, err := utils.ReadCSVFile(metadataFile)
	if err != nil {
		return err
	}

	var updatedRecords [][]string
	for _, record := range records {
		if record[0] != objectKey { // Exclude records that match the objectKey
			updatedRecords = append(updatedRecords, record)
		}
	}

	// Write the updated records back to objects.csv
	return utils.WriteCSVFile(metadataFile, updatedRecords)
}

// isBucketEmpty checks if a bucket contains any files other than objects.csv.
func isBucketEmpty(bucketPath string) (bool, error) {
	entries, err := os.ReadDir(bucketPath)
	if err != nil {
		return false, err
	}

	for _, entry := range entries {
		// Skip the metadata file, but return false if any other file is found
		if entry.Name() != "objects.csv" && !entry.IsDir() {
			return false, nil
		}
	}
	return true, nil
}
