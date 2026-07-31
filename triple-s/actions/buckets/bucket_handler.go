package buckets

import (
	"encoding/xml"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"triple-s/actions/objects"
	"triple-s/utils"
)

const (
	BucketsCSV  = "buckets.csv"
	ObjectsCSV  = "objects.csv"
	BaseDirPerm = os.ModePerm
)

func parseBucketAndObject(path string) (string, string) {
	parts := strings.SplitN(strings.Trim(path, "/"), "/", 2)

	if len(parts) < 2 {
		return parts[0], ""
	}

	return parts[0], parts[1]
}

// ServeHTTP handles incoming requests for BucketHandler
func (b *BucketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			b.ListBuckets(w, r)
		} else {
			b.ListObjectsInBucket(w, path)
		}
	case http.MethodPut:
		b.CreateBucket(w, r)
	case http.MethodDelete:
		b.DeleteBucket(w, r, path)
	default:
		http.Error(w, "Unsupported method", http.StatusMethodNotAllowed)
	}
}

// Helper function to write XML error responses
func (b *BucketHandler) respondWithError(w http.ResponseWriter, statusCode int, message string) {
	utils.WriteXMLError(w, statusCode, message)
}

// Helper function to check if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// ListObjectsInBucket returns a list of objects in the specified bucket
func (b *BucketHandler) ListObjectsInBucket(w http.ResponseWriter, bucketName string) {
	objectsCSVPath := filepath.Join(b.BaseDir, bucketName, ObjectsCSV)

	if !fileExists(objectsCSVPath) {
		b.respondWithError(w, http.StatusNotFound, "Bucket not found or has no objects")
		return
	}

	records, err := utils.ReadCSVFile(objectsCSVPath)
	if err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to read object metadata")
		return
	}

	var objectList []objects.Object
	for _, record := range records {
		if len(record) < 4 {
			continue
		}
		size, _ := strconv.Atoi(record[1])
		lastModified, _ := time.Parse(time.RFC3339, record[3])

		objectList = append(objectList, objects.Object{
			ObjectKey:    record[0],
			Size:         size,
			ContentType:  record[2],
			LastModified: lastModified,
		})
	}

	response := struct {
		XMLName xml.Name         `xml:"ListObjectsResponse"`
		Objects []objects.Object `xml:"Object"`
	}{
		Objects: objectList,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(response)
}

// ListBuckets returns a list of all buckets
func (b *BucketHandler) ListBuckets(w http.ResponseWriter, r *http.Request) {
	csvPath := filepath.Join(b.BaseDir, BucketsCSV)

	records, err := utils.ReadCSVFile(csvPath)
	if err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to read metadata")
		return
	}

	if len(records) > 0 && records[0][0] == "Name" && records[0][1] == "CreationTime" {
		records = records[1:] // Skip the header
	}

	var buckets []Bucket
	for _, record := range records {
		if len(record) < 4 {
			continue
		}
		createdTime, _ := time.Parse(time.RFC3339, record[1])
		lastModifiedTime, _ := time.Parse(time.RFC3339, record[2])

		buckets = append(buckets, Bucket{
			Name:             record[0],
			CreationTime:     createdTime,
			LastModifiedTime: lastModifiedTime,
			Status:           record[3],
		})
	}

	response := struct {
		XMLName xml.Name `xml:"ListBucketsResponse"`
		Buckets []Bucket `xml:"Bucket"`
	}{
		Buckets: buckets,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(response)
}

// DeleteBucket deletes a specified bucket
func (b *BucketHandler) DeleteBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	if bucketName == "" {
		b.respondWithError(w, http.StatusBadRequest, "Bucket name is empty")
		return
	}

	csvPath := filepath.Join(b.BaseDir, BucketsCSV)
	records, err := utils.ReadCSVFile(csvPath)
	if err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to read bucket metadata")
		return
	}

	bucketExists := false
	for _, record := range records {
		if record[0] == bucketName {
			bucketExists = true
			break
		}
	}

	if !bucketExists {
		b.respondWithError(w, http.StatusNotFound, "Bucket does not exist in metadata")
		return
	}

	bucketPath := filepath.Join(b.BaseDir, bucketName)
	if !fileExists(bucketPath) {
		b.respondWithError(w, http.StatusNotFound, "Bucket directory does not exist")
		return
	}

	objectsCSVPath := filepath.Join(bucketPath, ObjectsCSV)
	if fileExists(objectsCSVPath) {
		records, err := utils.ReadCSVFile(objectsCSVPath)
		if err != nil {
			b.respondWithError(w, http.StatusInternalServerError, "Failed to read object metadata")
			return
		}
		if len(records) > 0 {
			b.respondWithError(w, http.StatusConflict, "Cannot delete non-empty bucket")
			return
		}
	}

	if err := os.RemoveAll(bucketPath); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to delete bucket directory")
		return
	}

	if err := b.removeBucketMetadata(bucketName); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to update metadata")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CreateBucket creates a new bucket
func (b *BucketHandler) CreateBucket(w http.ResponseWriter, r *http.Request) {
	bucketName, objectKey := parseBucketAndObject(r.URL.Path)
	if err := utils.EnsureDirExists(b.BaseDir); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to create base directory")
		return
	}
	if bucketName == "" {
		b.respondWithError(w, http.StatusBadRequest, "Bucket name not specified")
		return
	}

	csvPath := filepath.Join(b.BaseDir, BucketsCSV)
	if err := utils.EnsureFileExists(csvPath); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to create buckets.csv")
		return
	}

	if !utils.ValidateBucketName(bucketName) {
		b.respondWithError(w, http.StatusBadRequest, "Invalid bucket name")
		return
	}
	if objectKey != "" && !utils.ValidateObjectKey(objectKey) {
		b.respondWithError(w, http.StatusBadRequest, "Invalid object key")
		return
	}
	unique, err := utils.CheckBucketUniqueness(bucketName, csvPath)
	if err != nil {
		b.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !unique {
		b.respondWithError(w, http.StatusConflict, "Bucket name already exists")
		return
	}

	bucketPath := filepath.Join(b.BaseDir, bucketName)
	if fileExists(bucketPath) {
		b.respondWithError(w, http.StatusConflict, "Bucket already exists")
		return
	}

	if err := os.Mkdir(bucketPath, BaseDirPerm); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to create bucket")
		return
	}

	now := time.Now()
	bucket := Bucket{
		Name:             bucketName,
		CreationTime:     now,
		LastModifiedTime: now,
		Status:           "marked for deletion",
	}

	if err := b.appendBucketMetadata(bucket); err != nil {
		b.respondWithError(w, http.StatusInternalServerError, "Failed to update metadata")
		return
	}

	response := struct {
		XMLName xml.Name `xml:"CreateBucketResponse"`
		Bucket  Bucket   `xml:"Bucket"`
	}{
		Bucket: bucket,
	}

	w.Header().Set("Content-Type", "application/xml")
	xml.NewEncoder(w).Encode(response)
}
