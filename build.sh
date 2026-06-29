#!/usr/bin/env bash
# 生产构建脚本 - 注入版本号，去除个人信息，多平台交叉编译
#
# 用法:
#   ./build.sh              # 编译当前平台（版本号从 VERSION 文件读取）
#   ./build.sh all          # 编译所有平台
#   ./build.sh darwin       # 只编译 macOS
#   ./build.sh linux        # 只编译 Linux
#   ./build.sh windows      # 只编译 Windows

set -e

cd "$(dirname "$0")"

# 版本号：从 VERSION 文件读取
VERSION=$(cat VERSION 2>/dev/null || echo "dev")
echo "版本: v$VERSION"
echo ""

export GOFLAGS="-trimpath -buildvcs=false"
export GOPROXY=${GOPROXY:-https://proxy.golang.org,direct}

mkdir -p dist

build_target() {
  local os=$1
  local arch=$2
  local suffix=$3
  local out="dist/keystore-${os}-${arch}${suffix}"

  echo "→ Building $os/$arch -> $out"

  CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
    go build \
      -trimpath \
      -ldflags="-s -w -buildid= -X keystore_cli/internal/version.Version=$VERSION" \
      -buildvcs=false \
      -o "$out" \
      .

  # 校验：扫描个人信息
  local leaks=$(strings "$out" 2>/dev/null | grep -cE "/Users/[a-zA-Z]|/home/[a-zA-Z]|$USER" || true)
  if [ "$leaks" -gt 0 ]; then
    echo "  ⚠️  发现 $leaks 处疑似路径泄露"
    strings "$out" | grep -E "/Users/[a-zA-Z]|/home/[a-zA-Z]|$USER" | head -3
  else
    echo "  ✓ 无泄露"
  fi

  local size=$(ls -lh "$out" | awk '{print $5}')
  echo "  Size: $size"
}

TARGET="${1:-current}"

case "$TARGET" in
  current)
    build_target "$(go env GOOS)" "$(go env GOARCH)" ""
    ;;
  darwin)
    build_target darwin arm64 ""
    build_target darwin amd64 ""
    ;;
  linux)
    build_target linux amd64 ""
    build_target linux arm64 ""
    ;;
  windows)
    build_target windows amd64 ".exe"
    build_target windows arm64 ".exe"
    ;;
  all)
    build_target darwin arm64 ""
    build_target darwin amd64 ""
    build_target linux amd64 ""
    build_target linux arm64 ""
    build_target windows amd64 ".exe"
    ;;
  *)
    echo "未知 target: $TARGET"
    echo "用法: $0 [current|darwin|linux|windows|all]"
    exit 1
    ;;
esac

echo ""
echo "=== 构建完成 (v$VERSION) ==="
ls -lh dist/ 2>/dev/null | tail -n +2
