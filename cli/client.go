package main

import (
	pb "caddr/gen/go"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	obj  pb.ObjectServiceClient
	ref  pb.RefServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn: conn,
		obj:  pb.NewObjectServiceClient(conn),
		ref:  pb.NewRefServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
