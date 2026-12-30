# 3xuipro v3.4.2 deployment correction

This fix addresses two usability/deployment issues in the first source package:

1. Stable install/update defaults are pinned to `v3.4.2-qos.2`; no `/releases/latest` lookup is used.
2. The panel self-updater downloads `update.sh` from `hfzjob/3xuipro` and queries releases from that same repository, not `MHSanaei/3x-ui`.
3. Client upload/download rate settings are moved to a dedicated **Speed Limit / 独立限速** tab in the add/edit client modal.

## UI location

Left sidebar → Clients / 客户端 → Add or Edit a client → Speed Limit / 独立限速.

## Version pin

The fixed release tag is `v3.4.2-qos.2`; the displayed base version remains `3.4.2`. Publish this tag in the `hfzjob/3xuipro` repository and ensure the release contains `x-ui-linux-amd64.tar.gz` and `x-ui-linux-arm64.tar.gz` before installing.

If changing to a later stable custom release, update `XUI_DEFAULT_RELEASE_TAG` defaults in `install.sh` and `update.sh`, plus `pinnedPanelReleaseTag` and `pinnedPanelReleaseVersion` in `internal/web/service/panel/panel.go`.

The source still requires the Go and Node toolchains declared by `go.mod` and `.nvmrc`; this correction does not claim a successful production build or runtime QoS verification.

## Downgrade protection

`install.sh` and `update.sh` refuse to replace a numerically newer installed panel (for example `3.13.0`) with the `3.4.2` upstream base. Do not bypass this until the database and configuration are backed up and downgrade compatibility has been checked. The guard can only be bypassed deliberately with `XUI_ALLOW_DOWNGRADE=true`; this is not recommended for a production panel.
