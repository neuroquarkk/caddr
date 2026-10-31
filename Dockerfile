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
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./cmd/server


# Run stage
FROM gcr.io/distroless/static-debian13 AS run
WORKDIR /app

COPY --from=builder /app/server .
USER nonroot:nonroot

CMD [ "./server" ]
