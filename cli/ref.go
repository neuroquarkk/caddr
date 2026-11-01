package main

import (
	pb "caddr/gen/go"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Client) cmdRef(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: caddr ref <set|get|ls|rm> [args]")
	}

	sub, args := strings.ToLower(args[0]), args[1:]
	switch sub {
	case "set":
		return c.cmdRefSet(ctx, args)
	case "get":
		return c.cmdRefGet(ctx, args)
	case "ls":
		return c.cmdRefLs(ctx, args)
	case "rm":
		return c.cmdRefRm(ctx, args)
	default:
		return fmt.Errorf("unknown ref command %q", sub)
	}
}

func (c *Client) cmdRefSet(ctx context.Context, args []string) error {
	if len(args) != 2 {
		return errors.New("usage: caddr ref set <name> <key>")
	}

	_, err := c.ref.CreateRef(ctx, &pb.CreateRefRequest{
		Name:     args[0],
		ObjectId: args[1],
	})

	if status.Code(err) == codes.AlreadyExists {
		_, err = c.ref.UpdateRef(ctx, &pb.UpdateRefRequest{
			Name:     args[0],
			ObjectId: args[1],
		})
	}
	return err
}

func (c *Client) cmdRefGet(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr ref get <name>")
	}

	resp, err := c.ref.GetRef(ctx, &pb.GetRefRequest{
		Name: args[0],
	})
	if err != nil {
		return err
	}

	fmt.Println(resp.ObjectId)
	return nil
}

func (c *Client) cmdRefLs(ctx context.Context, args []string) error {
	if len(args) != 0 {
		return errors.New("usage: caddr ref ls")
	}

	resp, err := c.ref.ListRefs(ctx, &pb.ListRefsRequest{})
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, r := range resp.Refs {
		fmt.Fprintf(w, "%s\t%s\n", r.Name, r.ObjectId)
	}
	return w.Flush()
}

func (c *Client) cmdRefRm(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: caddr ref rm <name>")
	}

	_, err := c.ref.DeleteRef(ctx, &pb.DeleteRefRequest{
		Name: args[0],
	})
	return err
}
