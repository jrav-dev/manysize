// Package storage guarda los ficheros en cualquier servicio compatible con S3.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/jrav-dev/manysize/internal/config"
)

// ErrNotFound: no hay nada guardado con esa clave.
var ErrNotFound = errors.New("no existe")

// Object es un fichero guardado. Hay que cerrar Body.
type Object struct {
	Body io.ReadCloser
	Size int64
	ETag string
	// Meta son los datos que se guardaron con él.
	Meta map[string]string
}

// S3 es un bucket.
type S3 struct {
	client *s3.Client
	bucket string
}

// New prepara el cliente; no se conecta todavía.
func New(cfg config.S3) *S3 {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: cfg.PathStyle,
		// Las sumas que añade el SDK por su cuenta no las entienden todos los
		// servicios compatibles.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &S3{client: client, bucket: cfg.Bucket}
}

// Check comprueba que el bucket existe y que las claves sirven.
func (s *S3) Check(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket})
	if isNotFound(err) {
		return fmt.Errorf("el bucket %q: %w", s.bucket, ErrNotFound)
	}
	return err
}

// CreateBucket crea el bucket. Solo lo usan las pruebas.
func (s *S3) CreateBucket(ctx context.Context) error {
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &s.bucket})
	return err
}

// Put guarda data en key. meta puede ser nil; sus nombres van en minúsculas.
func (s *S3) Put(ctx context.Context, key, contentType string, data []byte, meta map[string]string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        &s.bucket,
		Key:           &key,
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   &contentType,
		Metadata:      meta,
	})
	return err
}

// Get abre key, o devuelve ErrNotFound.
func (s *S3) Get(ctx context.Context, key string) (*Object, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if isNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &Object{
		Body: out.Body,
		Size: aws.ToInt64(out.ContentLength),
		ETag: aws.ToString(out.ETag),
		Meta: out.Metadata,
	}, nil
}

// List devuelve las claves que empiezan por prefix.
func (s *S3) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{Bucket: &s.bucket, Prefix: &prefix})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, obj := range page.Contents {
			keys = append(keys, aws.ToString(obj.Key))
		}
	}
	return keys, nil
}

// Delete borra key. Que ya no exista no es un error.
func (s *S3) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key})
	if isNotFound(err) {
		return nil
	}
	return err
}

func isNotFound(err error) bool {
	var noKey *types.NoSuchKey
	var notFound *types.NotFound
	if errors.As(err, &noKey) || errors.As(err, &notFound) {
		return true
	}
	var api smithy.APIError
	return errors.As(err, &api) && (api.ErrorCode() == "NoSuchKey" || api.ErrorCode() == "NoSuchBucket")
}
