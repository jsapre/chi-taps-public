package s3

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Adapter struct {
	client     *s3.Client
	bucketName string
}

func NewAdapter(region, bucketName, accessKeyID, secretAccessKey string) (*Adapter, error) {
	var opts []func(*config.LoadOptions) error
	opts = append(opts, config.WithRegion(region))

	if accessKeyID != "" && secretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		))
	}

	sdkConfig, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(sdkConfig)

	return &Adapter{
		client:     client,
		bucketName: bucketName,
	}, nil
}

func (a *Adapter) PutObject(userID, noteID string, data []byte) error {
	key := fmt.Sprintf("%s/%s", userID, noteID)
	_, err := a.client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(a.bucketName),
		Key:    aws.String(key),
		Body:   bytes.NewReader(data),
	})
	if err != nil {
		return fmt.Errorf("failed to put object to S3: %w", err)
	}
	slog.Debug("S3 Uploaded", "key", key)
	return nil
}

func (a *Adapter) GetObject(userID, noteID string) ([]byte, error) {
	key := fmt.Sprintf("%s/%s", userID, noteID)
	resp, err := a.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(a.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get object from S3: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read S3 object body: %w", err)
	}
	return data, nil
}

func (a *Adapter) DeleteObject(userID, noteID string) error {
	key := fmt.Sprintf("%s/%s", userID, noteID)
	_, err := a.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(a.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object from S3: %w", err)
	}
	slog.Debug("S3 Deleted", "key", key)
	return nil
}

func (a *Adapter) BulkDeleteObjects(userID string, noteIDs []string) error {
	for _, noteID := range noteIDs {
		if err := a.DeleteObject(userID, noteID); err != nil {
			slog.Error("Failed to delete S3 object during bulk delete", "userID", userID, "noteID", noteID, "error", err)
		}
	}
	return nil
}
