package blob

import (
	"context"
	"errors"
	"io"

	"caddr/internal/errs"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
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
