# -------- Builder --------
FROM golang:1.22 AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Disable CGO for a static binary
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go build -ldflags="-s -w" -o /out/app ./cmd/server

# -------- Runtime --------
FROM gcr.io/distroless/static-debian12

WORKDIR /
COPY --from=builder /out/app /app

EXPOSE 8080
USER 65532:65532

ENTRYPOINT ["/app"]
