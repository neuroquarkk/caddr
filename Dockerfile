FROM bufbuild/buf:1.73.0 AS buf-cli

# Build stage
FROM golang:1.27.0 AS builder
WORKDIR /app

COPY --from=buf-cli /usr/local/bin/buf /usr/local/bin/buf

COPY buf.yaml buf.gen.yaml ./
COPY /proto ./proto
RUN buf generate

COPY go.mod go.sum ./
RUN --mount=type=cache,id=caddr-mod-cache,target=/go/pkg/mod \
    go mod download && go mod verify

COPY . .
RUN --mount=type=cache,id=caddr-mod-cache,target=/go/pkg/mod \
    --mount=type=cache,id=caddr-build-cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/server ./cmd/server && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/cli ./cli


# Run stage
FROM alpine:3.24.3 AS run

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/bin/server /usr/local/bin/server
COPY --from=builder /app/bin/cli /usr/local/bin/caddr

USER appuser
WORKDIR /app
CMD [ "server" ]
