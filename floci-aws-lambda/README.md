
In this session we will build a couple of lambdas with the help of aws cli

1. Define your lambda.go code 
2. Compile it using below command, based on the target host machine architecture and parameters
	``` GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap lambda.go```
3. Zip the bootstrap into a function.zip
      ``` zip -j function.zip bootstrap```
4. Create the lambda using floci-lambds.sh specifying name of your lambda
5. Invoke your lambda function using floci-lambda.test.sh
