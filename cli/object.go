package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"

	pb "caddr/gen/go"
)

const uploadChunkSize = 64 * 1024

func (c *Client) cmdUpload(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr upload <file|->")
	}
	target := args[0]

	var (
		r  io.Reader
		ct string
	)

	if target == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(target)
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
		ct = mime.TypeByExtension(filepath.Ext(args[0]))
	}

	stream, err := c.obj.Upload(ctx)
	if err != nil {
		return err
	}

	buf := make([]byte, uploadChunkSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if err := stream.Send(&pb.UploadRequest{
				Chunk:       buf[:n],
				ContentType: ct,
			}); err != nil {
				if err == io.EOF {
					_, rerr := stream.CloseAndRecv()
					if rerr != nil {
						return rerr
					}
				}
				return fmt.Errorf("upload send: %w", err)
			}
		}

		if err == io.EOF {
			resp, err := stream.CloseAndRecv()
			if err != nil {
				return err
			}
			fmt.Printf("key: %s\n", resp.Key)
			return nil
		}
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
	}
}

func (c *Client) cmdDownload(ctx context.Context, args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: caddr download <key> [file]")
	}

	stream, err := c.obj.Download(ctx, &pb.DownloadRequest{Key: args[0]})
	if err != nil {
		return err
	}

	if _, err := stream.Header(); err != nil {
		return err
	}

	var (
		out = os.Stdout
		ok  = false
	)
	if len(args) == 2 {
		f, err := os.Create(args[1])
		if err != nil {
			return err
		}
		defer func() {
			f.Close()
			if !ok {
				os.Remove(args[1])
			}
		}()
		out = f
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			if len(args) == 2 {
				ok = true
			}
			return nil
		}

		if err != nil {
			return err
		}

		if _, err := out.Write(resp.Chunk); err != nil {
			return err
		}
	}
}

func (c *Client) cmdInfo(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr info <key>")
	}

	resp, err := c.obj.GetMetadata(ctx, &pb.GetMetadataRequest{
		Key: args[0],
	})
	if err != nil {
		return err
	}

	fmt.Printf("%-12s: %s\n", "key", resp.GetKey())
	fmt.Printf("%-12s: %d\n", "size_bytes", resp.GetSizeBytes())
	fmt.Printf("%-12s: %s\n", "hash", resp.GetHash())
	fmt.Printf("%-12s: %s\n", "content_type", resp.GetContentType())
	return nil
}

func (c *Client) cmdExists(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr exists <key>")
	}

	resp, err := c.obj.Exists(ctx, &pb.ExistsRequest{
		Key: args[0],
	})
	if err != nil {
		return err
	}

	fmt.Printf("key: %s - %t\n", args[0], resp.Exists)
	return nil
}

func (c *Client) cmdRm(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr rm <key>")
	}

	_, err := c.obj.Delete(ctx, &pb.DeleteRequest{
		Key: args[0],
	})
	return err
}

func (c *Client) cmdClaim(ctx context.Context, args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: caddr claim <hash> [content-type]")
	}

	var ct string
	if len(args) == 2 {
		ct = args[1]
	}

	resp, err := c.obj.Claim(ctx, &pb.ClaimRequest{
		Hash:        args[0],
		ContentType: ct,
	})
	if err != nil {
		return err
	}

	fmt.Println(resp.Key)
	return nil
}
