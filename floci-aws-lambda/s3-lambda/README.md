
# S3-Lambda-S3 Replication Pipeline in Floci-AWS

In this exercise, uploading an object to `bucket1` triggers an AWS Lambda function (`s3-lambda`) running in Floci, which reads the object and writes it under the same key into `bucket2`.

```mermaid
flowchart LR
    B1["bucket1"] -- "s3:ObjectCreated:Put" --> L["s3-lambda"]
    L -- "GetObject / PutObject" --> B2["bucket2"]

```
## Prerequisites & Environment

* Floci running locally
* AWS CLI
* `bucket1` and `bucket2` created in S3

## Setup Steps

### 1. Write `lambda.go`

Implement the Go Lambda handler (`events.S3Event`) that filters for `bucket1` and `ObjectCreated:` events, fetches the object from `bucket1`, and uploads it to `bucket2` using `aws-sdk-go-v2`.

### 2. Build the Lambda Binary (`bootstrap`)

Cross-compile the Go binary for Linux (`provided.al2023` custom runtime):

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap lambda.go

```

### 3. Package and Deploy `s3-lambda`

Zip `bootstrap` into `function.zip` and create/update `s3-lambda` on Floci (for example via `./s3-lambda.sh`), ensuring `S3_ENDPOINT` inside the Lambda environment points to Floci's container endpoint (`http://floci-lab:4566`).

```bash
zip -j function.zip bootstrap
./s3-lambda.sh

```

NOTE: Since lambda function runs inside it's own container, if we keep `S3_ENDPOINT=http://localhost:4566`, 
this would result into looking for bucket2 inside the lambda's own container when bucket2 lies inside the floci-lab-container.


```mermaid
flowchart LR
    subgraph LambdaContainer["Lambda Container (floci-aws-s3-lambda)"]
        Go["s3-lambda (Go binary)"]
        Localhost["localhost:4566 (Wrong: self)"]
        Go -. "If S3_ENDPOINT=localhost:4566" .-> Localhost
    end

    subgraph FlociContainer["Floci Container (floci-lab :4566)"]
        S3["S3 Service"]
        B1["bucket1"]
        B2["bucket2"]
        S3 --- B1
        S3 --- B2
    end

    Go -- "S3_ENDPOINT=http://floci-lab:4566 (GetObject / PutObject)" --> S3
```

### 4. Allow `bucket1` to Invoke `s3-lambda`

Add a resource-based permission on `s3-lambda` so Amazon S3 (`s3.amazonaws.com`), scoped to `bucket1`, can call `lambda:InvokeFunction`:

```bash
aws --endpoint-url http://localhost:4566 lambda add-permission \
  --function-name s3-lambda \
  --region us-east-1 \
  --statement-id s3-trigger-bucket1 \
  --action lambda:InvokeFunction \
  --principal s3.amazonaws.com \
  --source-arn arn:aws:s3:::bucket1

```

### 5. Configure Bucket Notification on `bucket1`

Save the notification configuration in `notification.json` targeting `s3-lambda` on `s3:ObjectCreated:Put`:

```json
{
  "LambdaFunctionConfigurations": [
    {
      "Id": "bucket1-to-lambda",
      "LambdaFunctionArn": "arn:aws:lambda:us-east-1:000000000000:function:s3-lambda",
      "Events": ["s3:ObjectCreated:Put"]
    }
  ]
}

```

Apply the notification configuration to `bucket1`:

```bash
aws --endpoint-url http://localhost:4566 s3api put-bucket-notification-configuration \
  --bucket bucket1 \
  --region us-east-1 \
  --notification-configuration file://notification.json

```

## Verification

Upload a test object to `bucket1` and confirm it is copied into `bucket2`:

```bash
echo "hello" > test.txt
aws --endpoint-url http://localhost:4566 s3 cp test.txt s3://bucket1/test.txt --region us-east-1
aws --endpoint-url http://localhost:4566 s3 ls s3://bucket2/ --region us-east-1

```
