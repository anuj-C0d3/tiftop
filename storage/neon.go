package storage

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type NeonStorage struct {
	client *s3.Client
	bucket string
	endpoint string
}

func NewNeonStorage(ctx context.Context) (*NeonStorage, error){
	cfg, err := config.LoadDefaultConfig(ctx);
	if err!=nil{
		return nil, err;
	}
	endpoint := os.Getenv("AWS_ENDPOINT_URL_S3")
	client := s3.NewFromConfig(cfg, func(o *s3.Options){
		o.BaseEndpoint = aws.String(endpoint);
		o.UsePathStyle = true;
	})

	return &NeonStorage{
		client: client,
		bucket: os.Getenv("NEON_STORAGE_BUCKET"),
		endpoint: endpoint,
	}, nil;
}

func (ns *NeonStorage) UploadProfileImage(ctx context.Context, userID string, data []byte, contentType string) (string, error) {
	ext := ".jpg"
	switch contentType {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	}

	// Matches your folder: assets/profile_images/<userID>.<ext>
	key := fmt.Sprintf("profile_images/%s%s", userID, ext)

	_, err := ns.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(ns.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("neon storage upload failed: %w", err)
	}

	// Public URL format for path-style S3 (requires bucket set to public_read in Neon Console)
	return fmt.Sprintf("%s/%s/%s", ns.endpoint, ns.bucket, key), nil
}