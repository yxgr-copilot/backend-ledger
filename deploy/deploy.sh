#!/bin/bash
# ============================================================
# deploy.sh - 服务器部署脚本
# 将后端服务部署到远程服务器
# 使用前请确保服务器已安装Docker和Docker Compose
# ============================================================

set -e  # 遇到错误立即退出

# ========== 配置 ==========
SERVER_HOST="119.91.55.84"              # 服务器地址
SERVER_USER="root"                       # SSH用户名
DEPLOY_DIR="/opt/ledger-server"          # 服务器上的部署目录
CONTAINER_NAME="ledger-server"           # Docker容器名
IMAGE_NAME="ledger-server"               # Docker镜像名
LOCAL_PORT=8080                          # 本地服务端口

# ========== 颜色输出 ==========
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

log_info()  { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# ========== 步骤1: 本地编译 ==========
log_info "步骤1: 编译Go二进制文件..."
cd "$(dirname "$0")/.."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o deploy/ledger-server ./cmd/server/
log_info "编译完成"

# ========== 步骤2: 打包上传 ==========
log_info "步骤2: 打包并上传到服务器..."
tar -czf deploy/deploy-package.tar.gz \
    deploy/ledger-server \
    config/config.yaml \
    deploy/docker-compose.yml \
    deploy/Dockerfile

scp deploy/deploy-package.tar.gz ${SERVER_USER}@${SERVER_HOST}:/tmp/
log_info "上传完成"

# ========== 步骤3: 服务器部署 ==========
log_info "步骤3: 在服务器上部署..."
ssh ${SERVER_USER}@${SERVER_HOST} << 'EOF'
set -e

DEPLOY_DIR="/opt/ledger-server"
CONTAINER_NAME="ledger-server"

# 创建部署目录
mkdir -p ${DEPLOY_DIR}/logs

# 解压部署包
cd /tmp
tar -xzf deploy-package.tar.gz
cp deploy/ledger-server ${DEPLOY_DIR}/
cp config/config.yaml ${DEPLOY_DIR}/config/
cp deploy/docker-compose.yml ${DEPLOY_DIR}/
cp deploy/Dockerfile ${DEPLOY_DIR}/
chmod +x ${DEPLOY_DIR}/ledger-server

# 停止旧容器
if docker ps -q -f name=${CONTAINER_NAME} | grep -q .; then
    echo "停止旧容器..."
    docker stop ${CONTAINER_NAME}
    docker rm ${CONTAINER_NAME}
fi

# 启动新容器
cd ${DEPLOY_DIR}
docker compose up -d

# 清理临时文件
rm -f /tmp/deploy-package.tar.gz

echo "部署完成!"
EOF

log_info "部署成功!"
log_info "服务地址: http://${SERVER_HOST}:${LOCAL_PORT}"
