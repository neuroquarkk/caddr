package blob

import (
	"context"
	"errors"
	"io"

	"caddr/internal/errs"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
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
		var nf *types.NotFound
		if errors.As(err, &nf) {
			return nil, errs.ErrObjectNotFound
		}
		return nil, err
	}
	return out.Body, nil
}

func (b *Blob) Delete(ctx context.Context, key string) error {
	_, err := b.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: b.bucket,
		Key:    aws.String(key),
	})
	return err
}

func (b *Blob) Exists(ctx context.Context, key string) (bool, error) {
	_, err := b.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: b.bucket,
		Key:    aws.String(key),
	})
	if err != nil {
		var nf *types.NotFound
		if errors.As(err, &nf) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
