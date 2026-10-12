package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	var (
		host string
		port int
	)

	flag.StringVar(&host, "host", "localhost", "server host")
	flag.IntVar(&port, "port", 8081, "server port")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	cmd, args := strings.ToLower(args[0]), args[1:]

	need := map[string]int{
		"ping":     0,
		"upload":   1,
		"download": 2,
		"delete":   1,
		"exists":   1,
		"stat":     1,
	}
	n, ok := need[cmd]
	if !ok || len(args) != n {
		flag.Usage()
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	conn, err := grpc.NewClient(
		fmt.Sprintf("%s:%d", host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		fmt.Printf("failed to create client: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	client := newClient(conn)

	var cErr error
	switch cmd {
	case "ping":
		cErr = client.ping(ctx)

	case "upload":
		cErr = client.upload(ctx, args[0])

	case "download":
		cErr = client.download(ctx, args[0], args[1])

	case "delete":
		cErr = client.delete(ctx, args[0])

	case "exists":
		cErr = client.exists(ctx, args[0])

	case "stat":
		cErr = client.getMetadata(ctx, args[0])
	}

	if cErr != nil {
		fmt.Println(cErr)
		os.Exit(1)
	}
}
