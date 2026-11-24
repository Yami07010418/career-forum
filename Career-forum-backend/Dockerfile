# ===== 第一阶段：编译 Go 程序 =====
FROM golang:1.24-alpine AS build
WORKDIR /src

# 国内服务器下载依赖慢时，可以在构建时传入：--build-arg GOPROXY=https://goproxy.cn,direct
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

# 先只复制依赖清单，依赖没变时可以复用缓存，加快重新构建
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

# ===== 第二阶段：只保留编译好的程序，镜像更小也更安全 =====
FROM alpine:3.20
RUN apk add --no-cache tzdata ca-certificates \
    && adduser -D -H -u 10001 app
ENV TZ=Asia/Tokyo
WORKDIR /app

COPY --from=build /out/server /app/server
COPY config.docker.yaml /app/config.yaml
RUN mkdir -p /app/logs && chown app /app/logs

USER app
EXPOSE 8081
CMD ["/app/server", "/app/config.yaml"]
