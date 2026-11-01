package interceptor

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var errUnauth = status.Error(codes.Unauthenticated, "unauthenticated")

type Auth struct {
	hash [sha256.Size]byte
}

func NewAuth(token string) *Auth {
	return &Auth{
		hash: sha256.Sum256([]byte(token)),
	}
}

func (a *Auth) check(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return errUnauth
	}

	vals := md.Get("authorization")
	if len(vals) == 0 {
		return errUnauth
	}

	sum := sha256.Sum256([]byte(vals[0]))
	if subtle.ConstantTimeCompare(a.hash[:], sum[:]) != 1 {
		return errUnauth
	}
	return nil
}

func (a *Auth) Unary(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	if err := a.check(ctx); err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

func (a *Auth) Stream(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	if err := a.check(ss.Context()); err != nil {
		return err
	}
	return handler(srv, ss)
}
