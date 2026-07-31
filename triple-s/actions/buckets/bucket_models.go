package buckets

import (
	"time"
)

type Bucket struct {
	Name             string    `xml:"Name"`
	CreationTime     time.Time `xml:"LastModified"`
	LastModifiedTime time.Time `xml:"CreationDate"`
	Status           string    `xml:"Status"`
}

type BucketHandler struct {
	BaseDir string
}
