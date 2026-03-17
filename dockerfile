# 使用Go 1.25作为基础镜像
FROM golang:1.25-alpine AS builder

# 安装依赖
RUN apk add --no-cache git python3 py3-pip ffmpeg

# 安装yt-dlp
RUN pip3 install yt-dlp

# 安装Scrapling
RUN pip3 install scrapling

# 安装single-file-cli
RUN apk add --no-cache curl unzip
RUN curl -L https://github.com/gildas-lormeau/single-file-cli/releases/latest/download/single-file-cli-linux-x64.zip -o single-file-cli.zip
RUN unzip single-file-cli.zip -d /usr/local/bin
RUN chmod +x /usr/local/bin/single-file

# 设置工作目录
WORKDIR /app

# 复制代码
COPY . .

# 构建应用
RUN go build -o catchalltomind ./cmd/server

# 使用轻量级镜像
FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache python3 py3-pip ffmpeg

# 安装yt-dlp和Scrapling
RUN pip3 install yt-dlp scrapling

# 复制single-file-cli
COPY --from=builder /usr/local/bin/single-file /usr/local/bin/

# 复制构建的应用
COPY --from=builder /app/catchalltomind /usr/local/bin/

# 创建数据目录
RUN mkdir -p /app/downloads /app/data

# 设置工作目录
WORKDIR /app

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["catchalltomind"]
