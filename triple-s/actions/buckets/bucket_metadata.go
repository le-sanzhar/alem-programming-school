package buckets

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"triple-s/utils"
)

// appendBucketMetadata adds a new bucket entry to buckets.csv in the base directory
func (b *BucketHandler) appendBucketMetadata(bucket Bucket) error {
	metadataFile := filepath.Join(b.BaseDir, "buckets.csv") // Path to buckets.csv in the base directory
	file, err := os.OpenFile(metadataFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Create a record from the bucket's metadata
	record := []string{
		bucket.Name,
		bucket.CreationTime.Format(time.RFC3339),
		bucket.LastModifiedTime.Format(time.RFC3339),
		bucket.Status,
	}
	return writer.Write(record)
}

// removeBucketMetadata deletes a specific bucket entry from buckets.csv
func (b *BucketHandler) removeBucketMetadata(bucketName string) error {
	metadataFile := filepath.Join(b.BaseDir, "buckets.csv")

	// Read all current records from buckets.csv
	records, err := utils.ReadCSVFile(metadataFile)
	if err != nil {
		return fmt.Errorf("failed to read metadata: %v", err)
	}

	// Create a temporary file to store updated data without the deleted bucket entry
	tempFile, err := os.CreateTemp(b.BaseDir, "buckets_temp_*.csv")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %v", err)
	}
	tempFilePath := tempFile.Name()
	defer func() {
		tempFile.Close()
		// Clean up the temp file if there’s an error
		if err != nil {
			os.Remove(tempFilePath)
		}
	}()

	// Initialize CSV writer for the temporary file
	writer := csv.NewWriter(tempFile)
	defer writer.Flush()

	// Write header row to the temporary file
	header := []string{"Name", "CreationTime", "LastModifiedTime", "Status"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %v", err)
	}

	// Write all records except the one to be deleted (identified by bucketName)
	for _, record := range records {
		if record[0] != bucketName {
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("failed to write record: %v", err)
			}
		}
	}

	// Ensure all data is flushed to the file
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("failed to flush writer: %v", err)
	}

	// Close the temp file before renaming it
	tempFile.Close()

	// Rename the temporary file to replace the original buckets.csv (atomic operation)
	if err := os.Rename(tempFilePath, metadataFile); err != nil {
		return fmt.Errorf("failed to rename temporary file: %v", err)
	}

	return nil
}
