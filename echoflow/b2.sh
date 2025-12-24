#!/bin/bash

# ubuntu 环境下的编译脚本

# 临时取消环境变量, 2025-12-16 不知道为啥，本地docker镜像里一直有这两个，干扰编译，先取消
unset HTTP_PROXY HTTPS_PROXY  

# 启用错误追踪
set -e

echo "==> 开始构建过程..."

# 设置时区为本地时区
echo "==> 设置时区为 Asia/Shanghai"
export TZ=Asia/Shanghai

# 基础版本号
base_version="0.7"
echo "==> 基础版本号: ${base_version}"

# 生成构建时间戳
echo "==> 生成构建时间戳..."
build_timestamp=$(date +"%Y%m%d%H%M%S")
echo "==> 时间戳: ${build_timestamp}"

# 完整版本号：基础版本号+构建时间戳
full_version="${base_version}.${build_timestamp}"
echo "==> 完整版本号: ${full_version}"

# ubuntu 环境下的编译命令
echo "==> 开始编译..."
go build -v -o "echolark_v${full_version}" -ldflags "-X main.Version=v${full_version} -X 'main.BuildTime=$(date +"%Y-%m-%d %H:%M:%S")'" || {
    echo "==> 编译失败!"
    exit 1
}
echo "==> 编译完成."

# 创建 dist 目录（如果不存在）
echo "==> 创建 dist 目录..."
mkdir -p dist

# 移动编译后的文件到 dist 目录
echo "==> 移动编译文件到 dist 目录..."
mv "echolark_v${full_version}" dist/ || {
    echo "==> 移动文件失败!"
    exit 1
}

echo "==> 构建成功完成! 输出文件: dist/echolark_v${full_version}"




