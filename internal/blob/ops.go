package blob

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
)

func (b *Blob) Upload(
	ctx context.Context,
	key string,
	r io.Reader,
) error {
	_, err := b.mngr.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: b.bucket,
		Key:    aws.String(key),
		Body:   r,
	})
	return err
}

func (b *Blob) Download(
	ctx context.Context,
	key string,
) (io.Reader, error) {
	out, err := b.mngr.GetObject(ctx, &transfermanager.GetObjectInput{
		Bucket: b.bucket,
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}
