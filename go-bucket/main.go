package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

func ask(r *bufio.Reader, q string) string {
	fmt.Print(q)
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		fmt.Println("Config error:", err)
		return
	}

	client := s3.NewFromConfig(cfg)
	r := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n1.Create bucket  2.Upload  3.Download  4.Delete entry  5.List  6.Delete bucket  0.Exit")
		switch ask(r, "> ") {
		case "1":
			b := ask(r, "Bucket: ")
			_, err = client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(b)})
		case "2":
			b := ask(r, "Bucket: ")
			p := ask(r, "File path: ")
			k := ask(r, "Key (blank=filename): ")
			if k == "" {
				k = filepath.Base(p)
			}
			f, e := os.Open(p)
			if e != nil {
				fmt.Println(e)
				continue
			}
			_, err = client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(b), Key: aws.String(k), Body: f})
			f.Close()
		case "3":
			b := ask(r, "Bucket: ")
			k := ask(r, "Key: ")
			outPath := ask(r, "Save as (blank=filename): ")
			if outPath == "" {
				outPath = filepath.Base(k)
			}
			resp, e := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(b), Key: aws.String(k)})
			if e != nil {
				fmt.Println(e)
				continue
			}
			out, e := os.Create(outPath)
			if e != nil {
				resp.Body.Close()
				fmt.Println(e)
				continue
			}
			_, err = io.Copy(out, resp.Body)
			out.Close()
			resp.Body.Close()
		case "4":
			b := ask(r, "Bucket: ")
			k := ask(r, "Key: ")
			_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(b), Key: aws.String(k)})
		case "5":
			b := ask(r, "Bucket: ")
			out, e := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(b)})
			if e != nil {
				fmt.Println(e)
				continue
			}
			for _, obj := range out.Contents {
				fmt.Printf("  %s (%d)\n", aws.ToString(obj.Key), aws.ToInt64(obj.Size))
			}
			continue
		case "6":
			b := ask(r, "Bucket: ")
			_, err = client.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(b)})
		case "0":
			return
		default:
			continue
		}

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("OK")
		}
	}
}
