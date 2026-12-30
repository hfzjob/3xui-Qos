# 3xuipro — 3X-UI v3.4.2 Per-Account QoS

本项目以用户提供的 MHSanaei/3x-ui `v3.4.2` 源码为基线，增加账号级上/下行 Mbps 限速。默认 `0` 表示不限速。

## 功能

- 在客户端新增/编辑窗口设置上传速度和下载速度（Mbps）。
- 同一个 3X-UI 账号的所有连接、设备共享该账号的上传和下载令牌桶；不是每条 TCP 连接各自获得一份限速。
- 不使用 tc/IFB/nftables，不为客户端分配独立端口，不增加常驻的 Python/Go 限速守护进程。
- 限速状态保存在内存；限速参数保存在原 3X-UI 数据库，并由面板生成权限为 `0600` 的 Xray runtime JSON。
- 修改限速后通过 Xray 重启加载新规则；不会仅依赖 Xray gRPC hot-apply。
- 新数据库列由 GORM AutoMigrate 添加，旧数据库缺省值为 0，不要求手动改表。
- 保留原项目的流量额度、自动续期、到期禁用、IP 限制与现有功能。

## 限速方向

- **上传**：客户端 → VPS / 代理服务器。
- **下载**：VPS / 代理服务器 → 客户端。
- 单位为 Mbps（十进制，1 Mbps = 1,000,000 bit/s）。
- `0` = 不限速。每个方向独立配置。
- 令牌桶允许约 1 秒速率额度的短时突发。
- 限速共享键使用 3X-UI 的账号 `email` 标识。它是本面板跨多入站和多协议共用的账号键；不是单条连接 ID。修改 email 会视为一个新账号键。

## 支持范围与边界

限速执行在 Xray-core dispatcher 的用户数据路径。标准 Xray dispatcher 路径能够拿到 `MemoryUser.Email` 的协议，会进入账号限速；**MTProto** 在本版本中由独立 `mtg` sidecar 处理，不经过该 dispatcher，因此不受此限速模块控制。WireGuard、Hysteria 以及其他特殊数据路径应在实际部署时分别做端到端测试，不能仅凭面板显示就认定已验证。

账号限速控制的是经过 Xray dispatcher 的代理数据，不等价于 Linux 网卡/整个 VPS 的物理带宽整形；面板本机流量、MTProto sidecar、其他非 Xray 服务不在此规则内。

## 构建要求

- Go `1.26.4` 或更新版本（根目录 `go.mod` 声明的工具链版本）。
- Node.js `22+` / npm `10+`。
- Linux 构建主机；面板依赖 SQLite CGO。
- 能访问 Go module proxy、npm registry、GitHub release 资源。

本地构建当前架构：

```bash
bash build.sh
```

交叉编译与正式发行请优先使用 `.github/workflows/release.yml` 的 GitHub Actions。该 workflow 会：

1. 从根 `go.mod` 固定的 Xray-core 版本取源码；
2. 应用 `patches/xray/dispatcher/qos.go` 对应的 dispatcher patch；
3. 编译面板和专用 Xray 二进制；
4. 为各平台生成 `x-ui-linux-<arch>.tar.gz`；
5. 推送 `v*.*.*` 标签时创建 GitHub Release。

## 上传到自己的仓库并发布

目标仓库：`https://github.com/hfzjob/3xuipro`

1. 在 GitHub 创建 `hfzjob/3xuipro` 仓库，默认分支设为 `main`。
2. 上传本项目全部文件和目录，保留 `.github/workflows/release.yml`、`patches/`、`scripts/`。
3. 确认仓库 Settings → Actions 允许运行 Actions。
4. 推送一次正式 tag（示例）：

```bash
git tag v3.4.2-qos.2
git push origin v3.4.2-qos.2
```

5. 等 GitHub Actions 的所有 Linux 架构构建成功，并在 Releases 页面确认存在 `x-ui-linux-amd64.tar.gz` / `x-ui-linux-arm64.tar.gz` 等资产。

> 本项目安装器和面板内更新器默认固定到 `v3.4.2-qos.2`，不会查询 `/releases/latest`，也不会下载官方 `MHSanaei/3x-ui` 的最新版。若要发布新的稳定版，需要同步修改 `install.sh`、`update.sh` 和 `internal/web/service/panel/panel.go` 中的固定 tag/version。

## 独立限速入口

登录面板后，进入左侧 **客户端（Clients）** 页面，新增或编辑一个客户端，在弹窗顶部选择 **独立限速** 标签，即可设置上传和下载 Mbps。设置为 `0` 表示不限速。该入口属于独立客户端管理表单，不会增加一个单独的左侧菜单项。

## 一键安装

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xuipro/main/install.sh)
```

更新：

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xuipro/main/update.sh)
```

卸载（会先备份 `/etc/x-ui`、`/usr/local/x-ui` 等目录，再启动原版卸载流程）：

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xuipro/main/uninstall.sh)
```

## 重要说明

- 本源码包是可复现的**开发交付**，不是已在生产 VPS 上实测的成品声明。当前制作环境只有 Go 1.23.2，无法满足源码要求的 Go 1.26.4；同时容器环境对外 DNS 解析失败，无法下载完整依赖。因此本地没有声称完成 Go 编译、运行态限速或多协议验收。真实构建应由上述 GitHub Actions 在联网 runner 上执行。
- 首次部署前请备份 `/etc/x-ui`、`/usr/local/x-ui` 和数据库。当前分支的上游基础版本是 3.4.2，构建标识为 `3.4.2-qos.2`；若现有服务器运行 3.13.0 等更高版本，不要直接降级。`update.sh` 默认会阻止这类降级。先在测试 VPS 验证数据库兼容与功能，再迁移正式环境。
- 此项目基于上游 3X-UI 代码和 Xray-core；请遵守仓库中的原项目 LICENSE 与第三方依赖许可。

### 限速生效时间

从客户端编辑窗口保存后，面板会标记 Xray 需要重载；现有任务每 30 秒检查一次，通常最迟在下一个检查周期内生效。旧连接会随着 Xray 进程重启断开并由客户端重连。若服务端有严格的长连接可用性要求，请先在维护窗口验证。

### Xray-core 固定版本

面板 `go.mod` 固定引用 `github.com/xtls/xray-core v1.260327.1-0.20260627131803-45cf2898ab12`。构建脚本会从该版本取源码并应用本仓库补丁；不从上游 Release 下载未经修改的 Xray 二进制。
