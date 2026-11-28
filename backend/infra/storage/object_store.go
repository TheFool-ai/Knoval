package storage

import "context"

// ObjectStore abstracts raw document object storage (S3 / MinIO).
type ObjectStore interface {
	Put(ctx context.Context, uri string, data []byte) error
	Get(ctx context.Context, uri string) ([]byte, error)
}
