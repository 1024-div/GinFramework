FROM golang:1.26.11-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./main.go

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /build/app ./app
# 复制配置文件
COPY config.yaml config_pro.yaml ./app/
EXPOSE 8081
CMD ["./app", "-e", "pro"]