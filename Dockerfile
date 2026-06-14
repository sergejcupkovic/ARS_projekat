# Build stage
FROM golang:1.26-alpine AS builder
WORKDIR /app
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server ./main.go

# Runtime stage
FROM alpine:3.18
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /app/server .
COPY swagger.yaml .
USER app
EXPOSE 8080
CMD ["./server"]