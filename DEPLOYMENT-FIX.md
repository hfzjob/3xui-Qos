# 3xui-Qos v3.4.2 部署说明

## 这份 ZIP 的用途

这是可上传到 `hfzjob/3xui-Qos` 仓库根目录的完整源码包。压缩包根目录就是项目根目录，上传时必须包括隐藏目录 `.github/`。

## 自动发布逻辑

推送到 `main` 后，`.github/workflows/release.yml` 会编译 Linux `amd64` 与 `arm64`；两种架构均成功后，自动创建或刷新固定 Release `v3.4.2-qos.3`，不需要手动创建 Git 标签。安装脚本只从 `hfzjob/3xui-Qos` 取对应 Release asset，不会访问官方 3X-UI Release。

在 GitHub 仓库 Settings → Actions → General → Workflow permissions 中启用 `Read and write permissions`，否则工作流无法创建 Release 和上传 assets。

## 安装命令

确认 Actions 成功、Releases 页面出现 `x-ui-linux-amd64.tar.gz` 后，在全新 Linux VPS 用 root 执行：

```bash
bash <(curl -4fsSL https://raw.githubusercontent.com/hfzjob/3xui-Qos/main/install.sh)
```

## 安全注意

此构建基于 3X-UI v3.4.2。若目标 VPS 已运行 v3.13.0 或更高版本，脚本会阻止自动降级。不要通过强制变量绕过检查，除非完成备份并在测试环境验证数据库兼容。

本地只能执行静态检查。实际编译由 GitHub Actions 完成，运行时限速必须在测试 VPS 以多设备、多连接进行验证。
