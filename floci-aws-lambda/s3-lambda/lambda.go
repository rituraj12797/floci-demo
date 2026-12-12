package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	eventSourceBucket   = "bucket1"
	targetStorageBucket = "bucket2"
)

var s3Client *s3.Client

func initS3Client(ctx context.Context) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := os.Getenv("S3_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://floci-lab:4566"
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	}), nil
}

func handler(ctx context.Context, s3Event events.S3Event) error {
	if s3Client == nil {
		var err error
		s3Client, err = initS3Client(ctx)
		if err != nil {
			return fmt.Errorf("init s3 client: %w", err)
		}
	}

	for _, rec := range s3Event.Records {
		if rec.S3.Bucket.Name != eventSourceBucket {
			return fmt.Errorf("invalid source bucket %s", rec.S3.Bucket.Name)
		}

		if !strings.HasPrefix(rec.EventName, "ObjectCreated:") {
			continue
		}

		key, err := url.QueryUnescape(rec.S3.Object.Key)
		if err != nil {
			key = rec.S3.Object.Key
		}

		object, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(eventSourceBucket),
			Key:    aws.String(key),
		})
		if err != nil {
			return fmt.Errorf("error fetching object from source: %w", err)
		}

		// in AWS go SDK V2 when not using HTTPS and transfering a non-seekable stream, the SDK calculates header checksum which requires seekable stream. so what we do is fetch the complete data and put it inside a buffer
		bodyBytes, err := io.ReadAll(object.Body)
		closeErr := object.Body.Close()
		if err != nil {
			return fmt.Errorf("error reading object body: %w", err)
		}
		if closeErr != nil {
			return fmt.Errorf("error closing object from source bucket: %w", closeErr)
		}

		_, putErr := s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(targetStorageBucket),
			Key:    aws.String(key),
			Body:   bytes.NewReader(bodyBytes),
		})
		if putErr != nil {
			return fmt.Errorf("error storing data to second bucket: %w", putErr)
		}

		if closeErr != nil {
			return fmt.Errorf("error closing object from source bucket: %w", closeErr)
		}
	}

	return nil
}

func main() {
	lambda.Start(handler)
}
