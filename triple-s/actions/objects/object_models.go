package objects

import (
	"time"
)

type Object struct {
	ObjectKey    string    `xml:"ObjectKey"`
	Size         int       `xml:"Size"`
	ContentType  string    `xml:"ContentType"`
	LastModified time.Time `xml:"LastModified"`
}
