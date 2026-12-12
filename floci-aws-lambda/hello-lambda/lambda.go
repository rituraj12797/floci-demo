package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

type Request struct {
	Name string `json:"name"`
}

func handler(ctx context.Context, req Request) (string, error) {
	if req.Name == "" {
		req.Name = "world"
	}
	return fmt.Sprintf("Hello, %s!", req.Name), nil
}

func main() {
	lambda.Start(handler)
}
