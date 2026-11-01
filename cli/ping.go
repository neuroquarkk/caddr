package main

import (
	"context"
	"fmt"
	"time"

	pb "caddr/gen/go"
)

func (c *Client) cmdPing(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if _, err := c.obj.Ping(ctx, &pb.PingRequest{}); err != nil {
		return fmt.Errorf("object ping: %w", err)
	}

	if _, err := c.ref.Ping(ctx, &pb.PingRequest{}); err != nil {
		return fmt.Errorf("ref ping: %w", err)
	}

	return nil
}
