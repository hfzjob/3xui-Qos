#!/bin/sh
set -eu

TARGET_ARCH="${1:-amd64}"
TARGET_VARIANT="${2:-}"
GOARCH="$TARGET_ARCH"
GOARM=""
FNAME="amd64"
MTG_ARCH="amd64"
MTG_FNAME="amd64"

case "$TARGET_ARCH" in
    amd64)
        GOARCH="amd64"; FNAME="amd64"; MTG_ARCH="amd64"; MTG_FNAME="amd64" ;;
    386|i386)
        GOARCH="386"; FNAME="386"; MTG_ARCH="386"; MTG_FNAME="386" ;;
    arm64|aarch64)
        GOARCH="arm64"; FNAME="arm64"; MTG_ARCH="arm64"; MTG_FNAME="arm64" ;;
    arm|armv7|armv6|armv5)
        GOARCH="arm"
        case "$TARGET_VARIANT" in
            v6) GOARM="6"; MTG_ARCH="armv6" ;;
            v5) GOARM="5"; MTG_ARCH="armv5" ;;
            *)  GOARM="7"; MTG_ARCH="armv7" ;;
        esac
        # Xray's process wrapper uses the runtime GOARCH name "arm32".
        FNAME="arm32"
        MTG_FNAME="arm"
        ;;
    *)
        echo "Unsupported Docker target architecture: $TARGET_ARCH/$TARGET_VARIANT" >&2
        exit 1
        ;;
esac

MTG_VER="2.2.8"
mkdir -p /app/build/bin
cd /app/build/bin

# Build the exact pinned Xray-core source patched by scripts/patch_xray_core.py.
# Do not download the upstream binary here: it would silently omit per-account QoS.
(
    cd /app/.build/xray-core
    CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOARM="$GOARM" \
        go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" \
        -o "/app/build/bin/xray-linux-${FNAME}" ./main
)

curl -sfLRO "https://github.com/9seconds/mtg/releases/download/v${MTG_VER}/mtg-${MTG_VER}-linux-${MTG_ARCH}.tar.gz"
tar -xzf "mtg-${MTG_VER}-linux-${MTG_ARCH}.tar.gz"
mv "mtg-${MTG_VER}-linux-${MTG_ARCH}/mtg" "mtg-linux-${MTG_FNAME}" 2>/dev/null || mv mtg "mtg-linux-${MTG_FNAME}"
rm -rf "mtg-${MTG_VER}-linux-${MTG_ARCH}" "mtg-${MTG_VER}-linux-${MTG_ARCH}.tar.gz"
chmod +x "mtg-linux-${MTG_FNAME}" "xray-linux-${FNAME}"

curl -sfLRO https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat
curl -sfLRO https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat
curl -sfLRo geoip_IR.dat https://github.com/chocolate4u/Iran-v2ray-rules/releases/latest/download/geoip.dat
curl -sfLRo geosite_IR.dat https://github.com/chocolate4u/Iran-v2ray-rules/releases/latest/download/geosite.dat
curl -sfLRo geoip_RU.dat https://github.com/runetfreedom/russia-v2ray-rules-dat/releases/latest/download/geoip.dat
curl -sfLRo geosite_RU.dat https://github.com/runetfreedom/russia-v2ray-rules/releases/latest/download/geosite.dat
