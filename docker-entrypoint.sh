#!/bin/sh
# campus-api Docker 入口点
# 修复挂载卷的权限，然后降权运行

set -e

# 确保日志目录存在且 appuser 可写
if [ -d "/app/logs" ]; then
    chown -R appuser:appuser /app/logs 2>/dev/null || true
fi

# 降权并执行主进程
exec su-exec appuser "$@"
