// Package storage uses the MinIO Go client for private S3-compatible buckets.
package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Bucket struct {
	client *minio.Client
	name   string
}

func Open(endpoint, region, name, access, secret string) (Bucket, error) {
	if access == "" || secret == "" || name == "" {
		return Bucket{}, errors.New("missing storage settings")
	}
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(access, secret, ""),
		Secure: true,
		Region: region,
	})
	return Bucket{client: client, name: name}, err
}

func (b Bucket) Check(ctx context.Context) error {
	exists, err := b.client.BucketExists(ctx, b.name)
	if err != nil || !exists {
		return errors.New("bucket unavailable")
	}
	return nil
}

// Compare the uploaded bytes with a fresh read before recording the object.
func (b Bucket) Put(ctx context.Context, key string, file io.Reader, size int64) ([]byte, error) {
	hash := sha256.New()
	_, err := b.client.PutObject(ctx, b.name, key, io.TeeReader(file, hash), size, minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		return nil, err
	}
	digest := hash.Sum(nil)
	if err = b.Read(ctx, key, digest, io.Discard); err != nil {
		return nil, err
	}
	return digest, nil
}

func (b Bucket) Read(ctx context.Context, key string, checksum []byte, destination io.Writer) error {
	object, err := b.client.GetObject(ctx, b.name, key, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = object.Close() }()
	hash := sha256.New()
	if _, err = io.Copy(io.MultiWriter(destination, hash), object); err != nil {
		return err
	}
	if !bytes.Equal(hash.Sum(nil), checksum) {
		return errors.New("object checksum mismatch")
	}
	return nil
}
