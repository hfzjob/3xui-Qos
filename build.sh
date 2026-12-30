#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

need() { command -v "$1" >/dev/null 2>&1 || { echo "缺少依赖：$1" >&2; exit 1; }; }
need go
need node
need npm
need python3
need curl

GO_VER="$(go version | awk '{print $3}' | sed 's/^go//')"
MIN_GO="1.26.4"
if [[ "$(printf '%s\n' "$MIN_GO" "$GO_VER" | sort -V | head -n1)" != "$MIN_GO" ]]; then
  echo "需要 Go >= ${MIN_GO}，当前为 ${GO_VER}" >&2
  exit 1
fi
NODE_MAJOR="$(node -p 'process.versions.node.split(".")[0]')"
if (( NODE_MAJOR < 22 )); then
  echo "需要 Node.js >= 22，当前为 $(node --version)" >&2
  exit 1
fi

ARCH="${GOARCH:-$(go env GOARCH)}"
if [[ "$ARCH" != "amd64" && "$ARCH" != "arm64" ]]; then
  echo "build.sh 本地构建目前支持 amd64 / arm64；其他架构请使用 GitHub Actions release workflow。" >&2
  exit 1
fi

mkdir -p .build dist/x-ui/bin
cp go.mod .build/go.mod.original
restore_go_mod() { cp .build/go.mod.original go.mod; }
trap restore_go_mod EXIT

echo "[1/5] 下载并准备固定版本 Xray-core..."
go mod download -json github.com/xtls/xray-core > .build/xray-module.json
XRAY_MODULE_DIR="$(python3 -c 'import json; print(json.load(open(".build/xray-module.json"))["Dir"])')"
rm -rf .build/xray-core
mkdir -p .build/xray-core
cp -a "$XRAY_MODULE_DIR"/. .build/xray-core/
python3 scripts/patch_xray_core.py .build/xray-core
go mod edit -replace=github.com/xtls/xray-core=./.build/xray-core

echo "[2/5] 构建前端..."
(cd frontend && npm ci && npm run build)

echo "[3/5] 编译 3X-UI 面板..."
CGO_ENABLED=1 go build -trimpath -buildvcs=false -o dist/x-ui/x-ui main.go

echo "[4/5] 编译带独立账号限速的 Xray-core..."
(
  cd .build/xray-core
  CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath -buildvcs=false \
    -ldflags="-s -w -buildid=" -o "$ROOT/dist/x-ui/bin/xray-linux-${ARCH}" ./main
)
chmod 0755 dist/x-ui/x-ui dist/x-ui/bin/xray-linux-${ARCH}
cp x-ui.sh x-ui.service.debian x-ui.service.arch x-ui.service.rhel dist/x-ui/

# Geodata files used by routing rules. The runtime can still start if these are
# not needed by the user's config, but standard installs expect them present.
curl -fsSL https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat -o dist/x-ui/bin/geoip.dat
curl -fsSL https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat -o dist/x-ui/bin/geosite.dat

echo "[5/5] 生成安装包..."
tar -czf "dist/x-ui-linux-${ARCH}.tar.gz" -C dist x-ui
printf '\n构建完成：%s\n' "$ROOT/dist/x-ui-linux-${ARCH}.tar.gz"
printf '注意：此脚本生成当前主机架构安装包；正式发布建议通过 GitHub Actions tag workflow。\n'
