#!/usr/bin/env bash
set -Eeuo pipefail

if [[ "${EUID}" -ne 0 ]]; then
  echo "请使用 root 执行：bash uninstall.sh" >&2
  exit 1
fi
if [[ ! -x /usr/bin/x-ui ]]; then
  echo "未找到 /usr/bin/x-ui，无法调用原版卸载流程。" >&2
  exit 1
fi

STAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP_DIR="/root/3xui-Qos-backup-${STAMP}"
mkdir -p "$BACKUP_DIR"
items=()
for path in /etc/x-ui /usr/local/x-ui /etc/default/x-ui /etc/sysconfig/x-ui /etc/conf.d/x-ui /etc/systemd/system/x-ui.service /etc/init.d/x-ui; do
  [[ -e "$path" ]] && items+=("$path")
done
if (( ${#items[@]} > 0 )); then
  tar -czf "$BACKUP_DIR/panel-data.tar.gz" "${items[@]}"
fi
printf '已备份现有配置/数据库（如存在）：%s\n' "$BACKUP_DIR"
printf '即将启动 3X-UI 原版卸载流程。该流程会停止服务并删除安装目录。\n'
exec /usr/bin/x-ui uninstall
