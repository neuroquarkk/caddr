package blob

import (
	"context"
	"fmt"

	"caddr/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Blob struct {
	client *s3.Client
	mngr   *transfermanager.Client
	bucket *string
}

func New(ctx context.Context, cfg *config.BlobConfig) (*Blob, error) {
	creds := credentials.NewStaticCredentialsProvider(
		cfg.Key, cfg.Secret, "",
	)

	awsCfg, err := awsConfig.LoadDefaultConfig(
		ctx,
		awsConfig.WithCredentialsProvider(creds),
		awsConfig.WithRegion("us-east-1"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to init aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = true
		o.DisableLogOutputChecksumValidationSkipped = true
	})

	if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(cfg.Bucket),
	}); err != nil {
		return nil, fmt.Errorf("failed to reach bucket %s: %w",
			cfg.Bucket, err)
	}

	mngr := transfermanager.New(client)

	return &Blob{
		client: client,
		mngr:   mngr,
		bucket: aws.String(cfg.Bucket),
	}, nil
}
