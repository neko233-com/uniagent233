#!/bin/bash
# install.sh
# Hermes Web Backend Installation Script for Linux/macOS

set -e

echo "====================================="
echo "  Hermes Web Backend Installation"
echo "====================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# 检查Go环境
echo -e "${YELLOW}Checking Go installation...${NC}"
if ! command -v go &> /dev/null; then
    echo -e "${RED}Go is not installed. Please install Go 1.21 or later.${NC}"
    echo -e "${RED}Download from: https://golang.org/dl/${NC}"
    exit 1
fi
GO_VERSION=$(go version)
echo -e "${GREEN}Go found: $GO_VERSION${NC}"

# 检查Node.js环境
echo -e "${YELLOW}Checking Node.js installation...${NC}"
if ! command -v node &> /dev/null; then
    echo -e "${RED}Node.js is not installed. Please install Node.js 18 or later.${NC}"
    echo -e "${RED}Download from: https://nodejs.org/${NC}"
    exit 1
fi
NODE_VERSION=$(node --version)
echo -e "${GREEN}Node.js found: $NODE_VERSION${NC}"

# 检查npm环境
echo -e "${YELLOW}Checking npm installation...${NC}"
if ! command -v npm &> /dev/null; then
    echo -e "${RED}npm is not installed. Please install npm 9 or later.${NC}"
    exit 1
fi
NPM_VERSION=$(npm --version)
echo -e "${GREEN}npm found: $NPM_VERSION${NC}"

# 安装Go依赖
echo -e "${YELLOW}Installing Go dependencies...${NC}"
go mod tidy
echo -e "${GREEN}Go dependencies installed successfully.${NC}"

# 安装前端依赖
echo -e "${YELLOW}Installing frontend dependencies...${NC}"
cd web
npm install
cd ..
echo -e "${GREEN}Frontend dependencies installed successfully.${NC}"

# 构建前端
echo -e "${YELLOW}Building frontend...${NC}"
cd web
npm run build
cd ..
echo -e "${GREEN}Frontend built successfully.${NC}"

# 构建后端
echo -e "${YELLOW}Building backend...${NC}"
go build -o hermes ./cmd/hermes/
echo -e "${GREEN}Backend built successfully.${NC}"

echo ""
echo -e "${CYAN}=====================================${NC}"
echo -e "${CYAN}  Installation Complete!${NC}"
echo -e "${CYAN}=====================================${NC}"
echo ""
echo -e "${YELLOW}To start the application, run:${NC}"
echo -e "  ./hermes"
echo ""
echo -e "${YELLOW}The application will be available at:${NC}"
echo -e "  http://localhost:8080"
echo ""
