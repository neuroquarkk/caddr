package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var (
		addr, token string
		secure      bool
	)

	flag.StringVar(&addr, "addr", "localhost:8081", "server address")
	flag.StringVar(&token, "token", "", "token file path")
	flag.BoolVar(&secure, "secure", true, "allow secure connection")
	flag.Parse()

	tok, err := loadToken(token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := run(ctx, addr, tok, secure, flag.Args()); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func loadToken(flagVal string) (string, error) {
	p := flagVal
	if p == "" {
		p = os.Getenv("AUTH_TOKEN_FILE")
	}

	if p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("read AUTH_TOKEN_FILE: %w", err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return p, nil
}

func run(
	ctx context.Context,
	addr, token string,
	secure bool,
	args []string,
) error {
	if len(args) == 0 {
		return fmt.Errorf("no command provided")
	}

	cmd, args := strings.ToLower(args[0]), args[1:]

	client, err := NewClient(addr, token, secure)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", addr, err)
	}
	defer client.Close()

	switch strings.ToLower(cmd) {
	case "upload":
		return client.cmdUpload(ctx, args)
	case "download":
		return client.cmdDownload(ctx, args)
	case "info":
		return client.cmdInfo(ctx, args)
	case "exists":
		return client.cmdExists(ctx, args)
	case "rm":
		return client.cmdRm(ctx, args)
	case "claim":
		return client.cmdClaim(ctx, args)
	case "ping":
		return client.cmdPing(ctx)
	case "ref":
		return client.cmdRef(ctx, args)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}
