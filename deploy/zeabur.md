# Zeabur 一键部署指南（零服务器 + 免费 HTTPS 域名）

仓库根目录的 [Dockerfile](../Dockerfile) 已将 **React 管理后台 + Go `migration-server`（Admin API / SDK API / Diff 服务 / 远程 `/mcp`）** 打包成单个约 25MB 的镜像，并自动适配 Zeabur 注入的 `PORT` 和 MySQL 环境变量。

## 部署步骤（约 3 分钟）

1. **推送代码到 GitHub**
   将当前仓库推送到你的 GitHub（公开或私有仓库均可）。

2. **在 Zeabur 创建项目并添加 MySQL**
   - 登录 https://zeabur.com/ → 新建 Project。
   - 点击 **Add Service → Prebuilt → MySQL**，等待 MySQL 启动。

3. **部署 Migration 平台（单服务）**
   - 在同一个 Project 中点击 **Add Service → Git**，选择本仓库（Zeabur 会自动识别根目录的 `Dockerfile` 开始构建）。
   - 在该服务的 **Variables（环境变量）** 中添加以下变量：

   | 变量名 | 示例值 / 说明 |
   |---|---|
   | `MIGRATION_AUTH_USERNAME` | `admin` |
   | `MIGRATION_AUTH_PASSWORD` | 设置你的管理员密码 |
   | `MIGRATION_AUTH_JWT_SECRET` | 任意 >= 32 字节的随机字符串 |
   | `MIGRATION_AUTH_INTERNAL_TOKEN` | 任意随机 Token（供 SDK 与 MCP 鉴权） |
   | `MYSQL_HOST` | `${MYSQL_HOST}`（直接引用同项目 MySQL 服务暴露的变量） |
   | `MYSQL_PORT` | `${MYSQL_PORT}` |
   | `MYSQL_USERNAME` | `${MYSQL_USERNAME}` |
   | `MYSQL_PASSWORD` | `${MYSQL_PASSWORD}` |
   | `MYSQL_DATABASE` | `${MYSQL_DATABASE}` |

   > 如果你希望直接填整条 DSN，也可以只配一个 `MIGRATION_MYSQL_DSN` 替代上面的 `MYSQL_*`。

4. **绑定免费 HTTPS 域名**
   - 打开该服务的 **Networking → Generate Domain**，输入自定义前缀（例如 `bulgat-migration`），立刻获得 `https://bulgat-migration.zeabur.app`（自带 HTTPS 证书）。

## 部署完成后的入口

- **管理后台 UI**：`https://<你的域名>.zeabur.app/`
- **远程 MCP 端点**：`https://<你的域名>.zeabur.app/mcp`（请求头带 `X-Internal-Token`）
- **CLI 连接**：`migration config url=https://<你的域名>.zeabur.app && migration login`
- **健康检查**：`https://<你的域名>.zeabur.app/healthz`
