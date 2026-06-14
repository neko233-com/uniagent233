# install.ps1
# Hermes Web Backend Installation Script for Windows

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  Hermes Web Backend Installation" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# 检查Go环境
Write-Host "Checking Go installation..." -ForegroundColor Yellow
$goVersion = go version 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "Go is not installed. Please install Go 1.21 or later." -ForegroundColor Red
    Write-Host "Download from: https://golang.org/dl/" -ForegroundColor Red
    exit 1
}
Write-Host "Go found: $goVersion" -ForegroundColor Green

# 检查Node.js环境
Write-Host "Checking Node.js installation..." -ForegroundColor Yellow
$nodeVersion = node --version 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "Node.js is not installed. Please install Node.js 18 or later." -ForegroundColor Red
    Write-Host "Download from: https://nodejs.org/" -ForegroundColor Red
    exit 1
}
Write-Host "Node.js found: $nodeVersion" -ForegroundColor Green

# 检查npm环境
Write-Host "Checking npm installation..." -ForegroundColor Yellow
$npmVersion = npm --version 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "npm is not installed. Please install npm 9 or later." -ForegroundColor Red
    exit 1
}
Write-Host "npm found: $npmVersion" -ForegroundColor Green

# 安装Go依赖
Write-Host "Installing Go dependencies..." -ForegroundColor Yellow
go mod tidy
if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to install Go dependencies." -ForegroundColor Red
    exit 1
}
Write-Host "Go dependencies installed successfully." -ForegroundColor Green

# 安装前端依赖
Write-Host "Installing frontend dependencies..." -ForegroundColor Yellow
Set-Location web
npm install
if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to install frontend dependencies." -ForegroundColor Red
    exit 1
}
Set-Location ..
Write-Host "Frontend dependencies installed successfully." -ForegroundColor Green

# 构建前端
Write-Host "Building frontend..." -ForegroundColor Yellow
Set-Location web
npm run build
if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to build frontend." -ForegroundColor Red
    exit 1
}
Set-Location ..
Write-Host "Frontend built successfully." -ForegroundColor Green

# 构建后端
Write-Host "Building backend..." -ForegroundColor Yellow
go build -o hermes.exe ./cmd/hermes/
if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to build backend." -ForegroundColor Red
    exit 1
}
Write-Host "Backend built successfully." -ForegroundColor Green

Write-Host ""
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  Installation Complete!" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "To start the application, run:" -ForegroundColor Yellow
Write-Host "  .\hermes.exe" -ForegroundColor White
Write-Host ""
Write-Host "The application will be available at:" -ForegroundColor Yellow
Write-Host "  http://localhost:8080" -ForegroundColor White
Write-Host ""
