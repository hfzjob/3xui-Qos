# 3xui-Qos — 3X-UI v3.4.2 Per-Account QoS

本仓库以用户提供的 MHSanaei/3x-ui `v3.4.2` 源码为基线，增加账号级上传/下载 Mbps 限速。默认 `0` 表示不限速。

## 核心功能

- 在客户端新增/编辑窗口增加独立的 **独立限速** 标签。
- 上传、下载速度分别设置，单位 Mbps。
- 同一个 3X-UI 账号的多个设备、多个连接共享限速额度，不是每条 TCP 连接各获得一份限速。
- 不使用 tc/IFB/nftables，不为每个客户端分配独立端口，不运行单独的限速守护进程。
- 限速参数保存在原 3X-UI 数据库，并由面板生成仅 root 可读的 Xray runtime 配置。
- 限速在 Xray dispatcher 的数据路径执行；修改后触发 Xray 重载。
- 尽量保留原有流量配额、到期禁用、IP 限制等功能。

## 限速方向与边界

- 上传：客户端 → VPS / 代理服务器。
- 下载：VPS / 代理服务器 → 客户端。
- `0` = 不限速；同一账号按 `email` 作为共享键。
- 令牌桶允许短时突发；实际速度受 VPS CPU、线路质量、协议、加密和客户端网络影响。
- MTProto 由独立 `mtg` sidecar 处理，不经过此 Xray dispatcher 限速路径；WireGuard、Hysteria 等独立/特殊数据路径需要单独端到端验证。不要仅凭表单出现就认为所有协议都已通过限速测试。

## 仓库与自动构建

**唯一项目仓库：** https://github.com/hfzjob/3xui-Qos

**主分支：** `main`

把本 ZIP 解压后的**全部内容直接上传到仓库根目录**，必须保留隐藏目录 `.github/`，特别是 `.github/workflows/release.yml`。不要把所有文件再套一层 `3x-ui-3.4.2/` 子目录。

然后提交到 `main`。仓库设置中请检查：

1. GitHub → Settings → Actions → General。
2. Workflow permissions 选择 **Read and write permissions**。
3. 保存后，推送本 ZIP 中的完整文件到 `main`。

推送成功后，打开 [GitHub Actions](https://github.com/hfzjob/3xui-Qos/actions)，等待 **Release 3X-UI** 工作流完成。向 `main` 推送时，工作流会在 Linux AMD64 和 ARM64 全部构建成功后，自动创建或更新固定版本 `v3.4.2-qos.3`，并上传：不需要你手动创建 Git 标签。工作流按顺序上传两个架构，降低并发创建 Release 时发生冲突的风险。

- `x-ui-linux-amd64.tar.gz`
- `x-ui-linux-arm64.tar.gz`

因此不需要你在本地安装 Go/Node，也不需要手动给服务器编译。**只有 Actions 成功且 [Releases 页面](https://github.com/hfzjob/3xui-Qos/releases)出现上述安装包后，服务器安装命令才可以执行。**

## 一键安装（Ubuntu / Debian 等 Linux）

在全新 VPS 或确认可安全安装的测试 VPS 上，以 root 执行：

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xui-Qos/main/install.sh)
```

脚本默认只安装本仓库固定版本 `v3.4.2-qos.3`，不会查询或下载官方 `MHSanaei/3x-ui` 最新版。脚本会先检查本仓库对应架构的 Release 文件；如果 Release 尚未构建完成或文件不存在，会提前退出，不会先执行系统依赖安装，也不会停止或删除现有面板。

## 更新

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xui-Qos/main/update.sh)
```

更新默认固定到本仓库 `v3.4.2-qos.3`。检测到当前版本数值高于目标版本（例如已安装 `3.13.0`）时，会拒绝静默降级。

## 卸载

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xui-Qos/main/uninstall.sh)
```

卸载脚本会先尝试备份 `/etc/x-ui`、`/usr/local/x-ui` 及相关服务文件，再调用面板自身卸载入口。

## 限速入口

左侧菜单 → **客户端（Clients）** → 新增或编辑客户端 → **独立限速** 标签。上传、下载分别填写 Mbps；填 `0` 表示不限速。

## 重要安全与兼容说明

- 当前源码基线是上游 **3X-UI v3.4.2**，不是 v3.13.0。若你的服务器当前运行 v3.13.0，安装/更新脚本会阻止直接降级。请先在干净测试 VPS 验证，不能直接对生产数据库强制降级。
- 部署前备份 `/etc/x-ui`、`/usr/local/x-ui` 和数据库。
- 本地已完成仓库地址、Shell 语法和工作流配置的静态检查；GitHub Actions 的联网编译结果和真实 VPS 限速行为，必须以你仓库 Actions / 测试结果为准。本文件不声称已经在你的服务器实测通过。
- 限速覆盖的是经过 Xray dispatcher 的数据流量，不等价于整个 VPS 网卡的系统级整形。

## 构建版本信息

- 基线：3X-UI `v3.4.2`
- 自定义 Release：`v3.4.2-qos.3`
- Go：`go.mod` 声明 Go `1.26.4`
- Node.js：`.nvmrc` 声明 Node.js `22`
- Xray-core：`go.mod` 固定版本，GitHub Actions 构建时应用 `scripts/patch_xray_core.py` 对应补丁。
