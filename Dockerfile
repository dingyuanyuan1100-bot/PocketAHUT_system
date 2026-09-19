# ============================================================
# Stage 1 — 构建
# ============================================================
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git upx ca-certificates tzdata

WORKDIR /build

# 只拷贝依赖文件，利用 Docker 层缓存
COPY go.mod go.sum ./
RUN go mod download

# 拷贝全部源码（含 web/admin/dist，go:embed 需要它）
COPY . .

# 构建为纯静态二进制并 UPX 压缩
RUN CGO_ENABLED=0 go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o /build/campus . && \
    upx --best --lzma /build/campus

# ============================================================
# Stage 2 — 运行时
# ============================================================
FROM alpine:latest

# 时区 & 证书（调用外部 HTTPS API 必需）
RUN apk --no-cache add ca-certificates tzdata wget su-exec
ENV TZ=Asia/Shanghai

# ponytail: GOMEMLIMIT 让 GC 在接近上限时提前回收，防 OOM kill
# 留 20% 余量给 goroutine 栈、OS 缓存等非堆内存
ENV GOMEMLIMIT=400MiB
ENV GOGC=100

WORKDIR /app

# 从构建阶段拷贝二进制、示例配置、入口脚本
COPY --from=builder /build/campus .
COPY --from=builder /build/configs/config.toml.example ./configs/config.toml.example
COPY docker-entrypoint.sh /app/docker-entrypoint.sh

# 日志目录 & 非 root 用户
RUN mkdir -p /app/logs /app/configs && \
    adduser -D -g '' appuser && \
    chown -R appuser:appuser /app && \
    chmod +x /app/docker-entrypoint.sh

EXPOSE 3000

# 健康检查：请求 SPA 首页
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:3000/ || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["./campus"]
