#!/bin/bash
# ============================================================
# deploy.sh - 服务器部署脚本
# 使用方法: ./deploy/deploy.sh
# 前提: 填写 deploy/env.conf 中的服务器信息
# ============================================================

set -e

# ========== 读取配置 ==========
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
source "$SCRIPT_DIR/env.conf"

# 检查必填项
if [ -z "$DEPLOY_HOST" ]; then
    echo "❌ 请先填写 deploy/env.conf 中的 DEPLOY_HOST（服务器IP）"
    exit 1
fi

# ========== 颜色输出 ==========
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info()  { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# SSH连接参数
SSH_OPTS="-p ${DEPLOY_PORT} -o StrictHostKeyChecking=no"
if [ -n "$DEPLOY_KEY" ]; then
    SSH_OPTS="$SSH_OPTS -i $DEPLOY_KEY"
fi
SSH_CMD="ssh $SSH_OPTS ${DEPLOY_USER}@${DEPLOY_HOST}"
SCP_CMD="scp $SSH_OPTS"

PROJECT_DIR="$SCRIPT_DIR/.."

# ========== 步骤1: 编译 ==========
log_info "步骤1: 编译Linux二进制文件..."
cd "$PROJECT_DIR"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o build/ledger-server-linux ./cmd/server/
log_info "编译完成"

# ========== 步骤2: 生成服务器配置文件 ==========
log_info "步骤2: 生成服务器配置文件..."
cat > /tmp/config.yaml << EOF
server:
  host: "0.0.0.0"
  port: ${SERVER_PORT}
  mode: "release"

database:
  host: "${DB_HOST}"
  port: ${DB_PORT}
  username: "${DB_USERNAME}"
  password: "${DB_PASSWORD}"
  dbname: "${DB_NAME}"
  charset: "utf8mb4"
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600

redis:
  host: "${REDIS_HOST}"
  port: ${REDIS_PORT}
  password: "${REDIS_PASSWORD}"
  db: 0

jwt:
  secret: "${JWT_SECRET}"
  expire_hours: ${JWT_EXPIRE_HOURS}

log:
  level: "info"
  filename: "logs/app.log"
  max_size: 100
  max_age: 30
  max_backups: 7
EOF
log_info "配置文件已生成"

# ========== 步骤3: 打包上传 ==========
log_info "步骤3: 打包并上传到服务器..."
cd "$PROJECT_DIR"
tar -czf /tmp/ledger-deploy.tar.gz \
    build/ledger-server-linux \
    deploy/docker-compose.yml \
    deploy/Dockerfile

$SCP_CMD /tmp/ledger-deploy.tar.gz ${DEPLOY_USER}@${DEPLOY_HOST}:/tmp/
$SCP_CMD /tmp/config.yaml ${DEPLOY_USER}@${DEPLOY_HOST}:/tmp/
log_info "上传完成"

# ========== 步骤4: 服务器部署 ==========
log_info "步骤4: 在服务器上部署..."
$SSH_CMD << 'REMOTE_EOF'
set -e

DEPLOY_DIR="/opt/ledger-server"
CONTAINER_NAME="ledger-server"

# 创建部署目录
mkdir -p ${DEPLOY_DIR}/logs

# 解压部署包
cd /tmp
tar -xzf ledger-deploy.tar.gz

# 复制文件
cp ledger-server-linux ${DEPLOY_DIR}/ledger-server
cp config.yaml ${DEPLOY_DIR}/config.yaml
cp docker-compose.yml ${DEPLOY_DIR}/
cp Dockerfile ${DEPLOY_DIR}/
chmod +x ${DEPLOY_DIR}/ledger-server

# 停止旧容器/进程
if docker ps -q -f name=${CONTAINER_NAME} | grep -q .; then
    echo "停止旧容器..."
    docker stop ${CONTAINER_NAME} 2>/dev/null || true
    docker rm ${CONTAINER_NAME} 2>/dev/null || true
fi

# 启动服务
cd ${DEPLOY_DIR}
docker compose up -d

# 清理临时文件
rm -f /tmp/ledger-deploy.tar.gz /tmp/config.yaml

echo "✅ 部署完成!"
REMOTE_EOF

log_info "部署成功!"
log_info "服务地址: http://${DEPLOY_HOST}:${SERVER_PORT}"
log_info "Swagger文档: http://${DEPLOY_HOST}:${SERVER_PORT}/swagger/index.html"
