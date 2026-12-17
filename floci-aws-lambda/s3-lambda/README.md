# S3 → Lambda → S3 Event-Driven Architecture & IAM Lab

End-to-end walkthrough of building an event-driven object pipeline (`bucket1` → Lambda `s3lambdas3` → `bucket2`) using **IAM identity-based policies**, **IAM role trust policies**, **Lambda resource-based policies**, and **S3 bucket event notifications** via the AWS CLI (`--profile floci`)[cite: 1, 2, 3, 4].

---

## Architecture Overview


```mermaid
flowchart LR
    B1[("S3: bucket1")]
    S3P["s3.amazonaws.com<br/>(Service Principal)"]
    L["Lambda: s3lambdas3<br/>(Resource-Based Policy:<br/>lambda:InvokeFunction)"]
    R["IAM Role: lambda-writer<br/>(Identity-Based Policy:<br/>s3:GetObject, s3:PutObject)"]
    B2[("S3: bucket2")]

    B1 -->|"s3:ObjectCreated:*"| S3P
    S3P -->|"InvokeFunction<br/>(SourceArn / SourceAccount)"| L
    L -.->|"Assumes Role"| R
    R -->|"s3:GetObject"| B1
    R -->|"s3:PutObject"| B2
```

1. **Hop 1 (S3 Event → Lambda):** An object created in `bucket1` triggers an `s3:ObjectCreated:*` notification sent by `s3.amazonaws.com` to invoke `s3lambdas3`[cite: 1, 8].
   * **Caller:** `s3.amazonaws.com` (AWS service principal; no identity-based policy on the bucket).
   * **Target:** Lambda function `s3lambdas3` (authorized via a **resource-based policy** allowing `lambda:InvokeFunction` with `aws:SourceArn` / `aws:SourceAccount` conditions)[cite: 1].
2. **Hop 2 (Lambda → S3 Read & Write):** During execution, `s3lambdas3` assumes the `lambda-writer` IAM role to read the incoming object from `bucket1` (`s3:GetObject`) and write the result to `bucket2` (`s3:PutObject`)[cite: 2, 3, 4].
   * **Caller:** `lambda-writer` IAM role (authorized via an **identity-based policy**).
   * **Target:** `bucket1` (`s3:GetObject`) and `bucket2` (`s3:PutObject`)[cite: 2, 3].
---

## Step-by-Step Setup & CLI Commands

### 1. Create S3 Buckets from CLI

Create the source bucket (`bucket1`) and destination bucket (`bucket2`)[cite: 4]:

```bash
aws --profile floci s3 mb s3://bucket1
aws --profile floci s3 mb s3://bucket2

```

*(If creating in a specific region or using `s3api`, pass `--region us-east-1` or `aws s3api create-bucket`.)*

---

### 2. Create the IAM Role (`lambda-writer`) from CLI

Create a trust policy file (`/tmp/lambda-trust-policy.json`) allowing `lambda.amazonaws.com` to assume the role:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowLambdaAssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": "lambda.amazonaws.com"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}

```

Create the IAM role and attach the trust policy:

```bash
aws --profile floci iam create-role \
  --role-name lambda-writer \
  --assume-role-policy-document file:///tmp/lambda-trust-policy.json

```

---

### 3. Identity-Based Policy Structure & Creation CLI Command

Identity-based policies attach to principals (users, groups, or roles) and **do not** include a `Principal` element (the attached identity is already the caller). Each statement in `"Statement"` contains:

* `Sid` *(optional)*: Alphanumeric statement identifier.
* `Effect`: `"Allow"` or `"Deny"`.
* `Action`: Allowed or denied API actions (e.g., `s3:GetObject`, `s3:PutObject`).
* `Resource`: Target ARNs (e.g., `arn:aws:s3:::bucket1/*`, `arn:aws:s3:::bucket2/*`).
* `Condition` *(optional)*: Extra context constraints (`AND` logic across conditions in a statement).

Initial policy JSON (`/tmp/lambda-writer-identity-policy.json`) granting `s3:PutObject` on `bucket2/*`:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "WriteObjectToBucket2",
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::bucket2/*"
    }
  ]
}

```

Create the customer-managed identity policy:

```bash
aws --profile floci iam create-policy \
  --policy-name lambda-writer-identity-policy \
  --description "Identity policy for writer-lambda" \
  --policy-document file:///tmp/lambda-writer-identity-policy.json

```

---

### 4. Attach the Identity Policy to `lambda-writer`

Attach the managed policy ARN to the `lambda-writer` role:

```bash
aws --profile floci iam attach-role-policy \
  --role-name lambda-writer \
  --policy-arn arn:aws:iam::000000000000:policy/lambda-writer-identity-policy

```

---

### 5. Build, Package, and Create the Lambda Function (`s3lambdas3`)

Build your Go Lambda binary for Linux (`provided.al2023` / custom runtime bootstrap) and package it into a deployment zip:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go
zip function.zip bootstrap

```

Create the Lambda function and attach the `lambda-writer` execution role:

```bash
aws --profile floci lambda create-function \
  --function-name s3lambdas3 \
  --runtime provided.al2023 \
  --handler bootstrap \
  --role arn:aws:iam::000000000000:role/lambda-writer \
  --zip-file fileb://function.zip

```

*(If updating an existing function's code instead of creating a new one, use `aws --profile floci lambda update-function-code --function-name s3lambdas3 --zip-file fileb://function.zip`.)*

---

### 6. Resource-Based Policy on Lambda & S3 Event Notification

Resource-based policies attach to resources (such as a Lambda function or S3 bucket) and **require** a `Principal` element specifying who is permitted (`"Service": "s3.amazonaws.com"`, an IAM user/role ARN under `"AWS"`, or `"*"`). `Resource` is still part of the resulting policy JSON (populated automatically by `lambda add-permission` from `--function-name`), and `Effect` is `"Allow"` for statements added via `add-permission`.

Add the resource-based permission allowing `bucket1` (`s3.amazonaws.com`) to invoke `s3lambdas3`:

```bash
aws --profile floci lambda add-permission \
  --function-name s3lambdas3 \
  --statement-id AllowBucket1Invokes3lambdas3 \
  --action lambda:InvokeFunction \
  --principal s3.amazonaws.com \
  --source-arn arn:aws:s3:::bucket1 \
  --source-account 000000000000

```

Configure `bucket1` to emit `s3:ObjectCreated:*` notifications to `s3lambdas3` (`/tmp/bucket1-notification.json`):

```json
{
  "LambdaFunctionConfigurations": [
    {
      "Id": "OnObjectCreatedInvokeLambda",
      "LambdaFunctionArn": "arn:aws:lambda:us-east-1:000000000000:function:s3lambdas3",
      "Events": [
        "s3:ObjectCreated:*"
      ]
    }
  ]
}

```

Apply the notification configuration to `bucket1`:

```bash
aws --profile floci s3api put-bucket-notification-configuration \
  --bucket bucket1 \
  --notification-configuration file:///tmp/bucket1-notification.json

```

---

### 7. Trigger the Pipeline by Uploading a File to S3

Upload a test file to `bucket1` and verify it lands in `bucket2`:

```bash
echo "sample payload" > /tmp/randomtxt.txt
aws --profile floci s3 cp /tmp/randomtxt.txt s3://bucket1/randomtxt.txt
aws --profile floci s3 ls s3://bucket2/

```

---

## Extra & Inspection CLI Commands Used

### 1. List All Lambda Functions

```bash
aws --profile floci lambda list-functions

```

### 2. List All Customer-Managed (User-Maintained) IAM Policies

```bash
aws --profile floci iam list-policies --scope Local

```

### 3. Update a User-Defined (Customer-Managed) IAM Policy

When the initial test failed with `AccessDenied` on `s3:GetObject` for `bucket1/randomtxt.txt` because `lambda-writer-identity-policy` only allowed `s3:PutObject` on `bucket2/*`, we created a new policy version (`v3`) adding `s3:GetObject` on `arn:aws:s3:::bucket1/*` and set it as default:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadSourceObjectFromBucket1",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::bucket1/*"
    },
    {
      "Sid": "WriteProcessedObjectToBucket2",
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::bucket2/*"
    }
  ]
}

```

```bash
aws --profile floci iam create-policy-version \
  --policy-arn arn:aws:iam::000000000000:policy/lambda-writer-identity-policy \
  --policy-document file:///tmp/lambda-writer-policy-v3.json \
  --set-as-default

```

### 4. View the Resource-Based Policy of a Lambda Function

```bash
aws --profile floci lambda get-policy --function-name s3lambdas3

```

### 5. Additional Inspection & Policy-Editing Commands Used

```bash
# Inspect policy metadata and a specific policy version
aws --profile floci iam get-policy \
  --policy-arn arn:aws:iam::000000000000:policy/lambda-writer-identity-policy

aws --profile floci iam get-policy-version \
  --policy-arn arn:aws:iam::000000000000:policy/lambda-writer-identity-policy \
  --version-id v2

# Inspect S3 bucket notification configuration on bucket1
aws --profile floci s3api get-bucket-notification-configuration --bucket bucket1

# Remove and re-add a Lambda resource-policy statement (e.g., to fix SourceArn)
aws --profile floci lambda remove-permission \
  --function-name s3lambdas3 \
  --statement-id AllowBucket1Invokes3lambdas3

aws --profile floci lambda add-permission \
  --function-name s3lambdas3 \
  --statement-id AllowBucket1Invokes3lambdas3 \
  --action lambda:InvokeFunction \
  --principal s3.amazonaws.com \
  --source-arn arn:aws:s3:::bucket1 \
  --source-account 000000000000

```

---

## Troubleshooting

* **Missing `s3:GetObject` on `lambda-writer`:** Uploading `randomtxt.txt` invoked `s3lambdas3`, but reading from `bucket1` returned `403 AccessDenied` until `s3:GetObject` on `arn:aws:s3:::bucket1/*` was added to `lambda-writer-identity-policy`.


* **Large object (`3.4 GB` `.mkv`) & exit status `137`:** Uploading a `3.4 GB` file via multipart upload (`parts=435`) triggered `s3lambdas3`, and the Lambda worker container exited with status `137` (`SIGKILL` = `128 + 9`), pointing to memory pressure / OOM when handling large objects in memory rather than streaming chunks (`io.Copy`).
