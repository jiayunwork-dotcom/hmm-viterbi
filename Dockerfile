# 单阶段构建镜像：保留完整 Go 工具链，容器内可直接修改、构建与测试。
FROM golang:1.21-alpine

ENV GOTOOLCHAIN=local
ENV CGO_ENABLED=0

WORKDIR /app

# 先复制依赖清单并预下载（利用 Docker 层缓存；本仓纯标准库，无第三方依赖）。
COPY go.mod go.sum ./
RUN go mod download

# 复制全部源码与算例。
COPY . .

# 预编译一次，把构建缓存留在镜像内。
RUN go build -o /hmm-viterbi .

ENTRYPOINT ["/hmm-viterbi"]
