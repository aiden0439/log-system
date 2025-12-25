# 阶段 1：编译
FROM golang:1.23-alpine AS builder

WORKDIR /app

# 1. 先拷贝根目录下的 go.mod (和 go.sum)
# 注意：这里假设构建命令是在根目录运行的
COPY go.mod ./
# COPY go.sum ./
RUN go mod download

# 2. 再拷贝 mock-web 目录下的源代码
# 我们把 mock-web 的代码拷贝到容器里的 /app/mock-web 目录下
COPY . .

# 3. 编译
# 注意编译路径变了，指向 ./mock-web/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -v -o mock-web ./cmd/mock-web/main.go

# 阶段 2：运行
FROM alpine:latest
WORKDIR /root/

# 从 builder 阶段拷贝编译好的二进制文件
COPY --from=builder /app/mock-web .

CMD ["./mock-web"]