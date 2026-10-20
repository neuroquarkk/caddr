package main

import (
	"context"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"

	pb "caddr/gen/go"

	"google.golang.org/grpc"
)

type client struct {
	client pb.ObjectServiceClient
}

func newClient(conn *grpc.ClientConn) *client {
	return &client{client: pb.NewObjectServiceClient(conn)}
}

func (c *client) ping(ctx context.Context) error {
	resp, err := c.client.Ping(ctx, &pb.PingRequest{})
	if err != nil {
		return err
	}
	fmt.Println(resp.Message)
	return nil
}

func (c *client) upload(ctx context.Context, fp string) error {
	file, err := os.Open(fp)
	if err != nil {
		return err
	}
	defer file.Close()

	stream, err := c.client.Upload(ctx)
	if err != nil {
		return err
	}

	buf := make([]byte, 64*1024)
	ct := mime.TypeByExtension(filepath.Ext(fp))

	for {
		n, err := file.Read(buf)
		if n > 0 {
			if err := stream.Send(
				&pb.UploadRequest{Chunk: buf[:n], ContentType: ct},
			); err != nil {
				return err
			}
			ct = ""
		}

		if err == io.EOF {
			resp, err := stream.CloseAndRecv()
			if err != nil {
				return err
			}
			fmt.Println(resp.Key)
			return nil
		}

		if err != nil {
			return err
		}
	}
}

func (c *client) download(
	ctx context.Context,
	key string,
	out string,
) error {
	stream, err := c.client.Download(ctx, &pb.DownloadRequest{Key: key})
	if err != nil {
		return err
	}

	hdr, err := stream.Header()
	if err != nil {
		return err
	}

	ct := "unknown"
	if v := hdr.Get("x-content-type"); len(v) > 0 {
		ct = v[0]
	}

	out = withExt(out, ct)
	file, err := os.Create(out)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		file.Close()
		if !ok {
			os.Remove(out)
		}
	}()

	var total int64

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		n, err := file.Write(resp.Chunk)
		if err != nil {
			return err
		}
		total += int64(n)
	}

	ok = true
	fmt.Printf("wrote %d bytes to %s\n", total, out)
	return nil
}

func (c *client) delete(ctx context.Context, key string) error {
	_, err := c.client.Delete(ctx, &pb.DeleteRequest{
		Key: key,
	})
	return err
}

func (c *client) exists(ctx context.Context, key string) error {
	resp, err := c.client.Exists(ctx, &pb.ExistsRequest{
		Key: key,
	})
	if err != nil {
		return err
	}
	fmt.Printf("key=%s, exists=%t\n", key, resp.Exists)
	return nil
}

func (c *client) getMetadata(ctx context.Context, key string) error {
	resp, err := c.client.GetMetadata(ctx, &pb.GetMetadataRequest{
		Key: key,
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
