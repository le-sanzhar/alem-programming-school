package objects

import (
	"encoding/xml"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"triple-s/utils"
)

type ObjectHandler struct {
	BaseDir string
}

// ServeHTTP routes incoming requests for ObjectHandler based on the HTTP method.
func (o *ObjectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		o.GetObject(w, r)
	case http.MethodPut:
		o.UploadObject(w, r)
	case http.MethodDelete:
		o.DeleteObject(w, r)
	default:
		http.Error(w, "Unsupported method", http.StatusMethodNotAllowed)
	}
}

// DeleteObject removes an object from a bucket and updates bucket metadata if needed
func (o *ObjectHandler) DeleteObject(w http.ResponseWriter, r *http.Request) {
	bucketName, objectKey := parseBucketAndObject(r.URL.Path)
	bucketPath := filepath.Join(o.BaseDir, bucketName)

	// Check if the bucket exists
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		utils.WriteXMLError(w, http.StatusNotFound, "Bucket does not exist")
		return
	}

	// Verify the existence of the object file
	objectPath := filepath.Join(bucketPath, objectKey)
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		utils.WriteXMLError(w, http.StatusNotFound, "Object not found")
		return
	}

	// Delete the object file
	if err := os.Remove(objectPath); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to delete object")
		return
	}

	// Remove object's metadata from objects.csv
	if err := removeObjectMetadata(bucketPath, objectKey); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to update object metadata")
		return
	}

	// Check if the bucket is now empty (excluding objects.csv)
	empty, err := isBucketEmpty(bucketPath)
	if err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to verify bucket status")
		return
	}

	// Update bucket status based on whether it is empty
	newStatus := "active"
	if empty {
		newStatus = "marked for deletion"
	}
	if err := updateBucketMetadata(o.BaseDir, bucketName, time.Now(), newStatus); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to update bucket metadata")
		return
	}

	// Respond with 204 No Content if deletion is successful
	w.WriteHeader(http.StatusNoContent)
}

// GetObject retrieves an object from a specified bucket
func (o *ObjectHandler) GetObject(w http.ResponseWriter, r *http.Request) {
	bucketName, objectKey := parseBucketAndObject(r.URL.Path)
	bucketPath := filepath.Join(o.BaseDir, bucketName)

	// Check if the bucket exists
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		utils.WriteXMLError(w, http.StatusNotFound, "Bucket does not exist")
		return
	}

	// Verify the existence of the object file
	objectPath := filepath.Join(bucketPath, objectKey)
	file, err := os.Open(objectPath)
	if err != nil {
		utils.WriteXMLError(w, http.StatusNotFound, "Object not found")
		return
	}
	defer file.Close()

	// Determine the content type based on the file extension
	contentType := getContentType(objectPath)
	w.Header().Set("Content-Type", contentType)

	// Stream the object content to the response
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, file); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to retrieve object")
	}
}

// UploadObject handles uploading or overwriting an object and updates metadata.
func (o *ObjectHandler) UploadObject(w http.ResponseWriter, r *http.Request) {
	bucketName, objectKey := parseBucketAndObject(r.URL.Path)
	bucketPath := filepath.Join(o.BaseDir, bucketName)

	// Check if the bucket exists
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		utils.WriteXMLError(w, http.StatusNotFound, "Bucket does not exist")
		return
	}

	// Create or overwrite the object file at the specified path
	objectPath := filepath.Join(bucketPath, objectKey)
	file, err := os.Create(objectPath)
	if err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Could not save object")
		return
	}
	defer file.Close()

	// Write the uploaded content to the file and record the size
	size, err := io.Copy(file, r.Body)
	if err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to save object")
		return
	}

	// Set Content-Type based on the header or default to binary if not specified
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Prepare object metadata
	lastModified := time.Now()
	objectMetadata := []string{
		objectKey,
		strconv.FormatInt(size, 10),
		contentType,
		lastModified.Format(time.RFC3339),
	}

	// Update or add object metadata in objects.csv
	if err := updateObjectMetadata(bucketPath, objectKey, objectMetadata); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to update object metadata")
		return
	}

	// Update bucket's LastModifiedTime in buckets.csv
	if err := updateBucketMetadata(o.BaseDir, bucketName, lastModified, "active"); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "Failed to update bucket metadata")
		return
	}

	// Send a success response in XML format
	response := struct {
		XMLName xml.Name `xml:"UploadObjectResponse"`
		Object  Object   `xml:"Object"`
	}{
		Object: Object{
			ObjectKey:    objectKey,
			Size:         int(size),
			ContentType:  contentType,
			LastModified: lastModified,
		},
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(response)
}
