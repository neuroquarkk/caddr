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
		fmt.Println("failed to create client: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	client := newClient(conn)

	switch cmd {
	case "ping":
		err := client.ping(ctx)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

	case "upload":
		err := client.upload(ctx, args[0])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

	case "download":
		err := client.download(ctx, args[0], args[1])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
}
