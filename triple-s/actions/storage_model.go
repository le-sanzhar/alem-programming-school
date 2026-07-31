package actions

import (
	"triple-s/actions/buckets"
	"triple-s/actions/objects"
)

type Storage struct {
	Bucket []buckets.Bucket
	Object []objects.Object
}
