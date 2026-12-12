#!/usr/bin/env bash

set -e
set -a
source .env
set +a


aws --endpoint-url http://localhost:4566 lambda invoke \
  --function-name hello-lambda \
  --region us-east-1 \
  --cli-binary-format raw-in-base64-out \
  --payload '{"name":"Ritu Raj"}' \
  out.json && cat out.json
