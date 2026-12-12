#!/usr/bin/env bash
set -e

set -a
source .env
set +a

aws --endpoint-url http://localhost:4566 lambda create-function \
  --function-name s3-lambda\
  --region us-east-1 \
  --runtime provided.al2023 \
  --architectures x86_64 \
  --role arn:aws:iam::000000000000:role/lambda-role \
  --handler bootstrap \
  --zip-file fileb://function.zip
