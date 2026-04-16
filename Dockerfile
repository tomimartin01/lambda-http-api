FROM --platform=linux/arm64 golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o /bootstrap ./cmd/lambda

FROM --platform=linux/arm64 public.ecr.aws/lambda/provided:al2023
COPY --from=builder /bootstrap /var/task/bootstrap
ENTRYPOINT ["/var/task/bootstrap"]