# 第一阶段：构建应用
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod ./
COPY go.sum ./

# 复制整个项目
COPY . .

# 添加证书
COPY /docker/cert/AvayaITrootCA2.crt /usr/local/share/ca-certificates/
COPY /docker/cert/AvayaITserverCA2.crt /usr/local/share/ca-certificates/
COPY /docker/cert/Zscaler.crt /usr/local/share/ca-certificates/
RUN update-ca-certificates

# 编译可执行文件
RUN go build -o app

# 第二阶段：创建轻量级运行环境
FROM alpine:latest

WORKDIR /root/

# 拷贝证书
COPY --from=builder /etc/ssl/certs /etc/ssl/certs

# 仅复制编译后的二进制文件
COPY --from=builder /app/ .
#COPY --from=builder /app/.env .
#COPY --from=builder /app/cert.pem .
#COPY --from=builder /app/key.pem .
#COPY --from=builder /app/hk-epd/ .
# 设置运行端口
EXPOSE 8090

# 运行程序
CMD ["./app"]
