package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	REGION := os.Getenv("ENV_AWS_REGION")
	KEY := os.Getenv("ENV_AWS_KEY")
	SECRET := os.Getenv("ENV_AWS_SECRET")
	ENDPOINT := os.Getenv("ENV_AWS_ENDPOINT")

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(REGION),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(KEY, SECRET, ""),
		),
		config.WithBaseEndpoint(ENDPOINT),
	)
	if err != nil {
		log.Fatal(err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	out, err := client.ListBuckets(context.TODO(), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(out.Buckets)
}
