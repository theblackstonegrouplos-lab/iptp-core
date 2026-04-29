# Build Phase
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Statically linkage binaries mapping out core
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /go/bin/app ./cmd/nodeB/main.go

# Execution Phase (Slim)
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

# Non-root context
RUN addgroup -S runner && adduser -S runner -G runner
USER runner

COPY --from=builder /go/bin/app .

CMD ["./app"]
