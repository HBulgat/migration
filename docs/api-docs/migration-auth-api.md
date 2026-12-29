# 认证与鉴权接口文档（Go v2）

服务标识：`bulgat.migration.admin`（`--mode=admin` 或 `--mode=all`）

## 1. 安全机制总览

| 端点范围 | 鉴权方式 | 失败响应 |
|---|---|---|
| `GET /api/v1/auth/challenge`、`POST /api/v1/auth/login` | 公开（Challenge-Response 非明文登录） | HTTP 200 + 业务错误码 `400/401` |
| `/api/v1/**`（除登录与 Diff 上报） | `Authorization: Bearer <JWT>`（HS256 + 登出撤销黑名单） | HTTP 200 + `code=401` JSON |
| `/api/internal/sdk/**`、`/api/v1/diff*` | `X-Internal-Token: <MIGRATION_AUTH_INTERNAL_TOKEN>` | HTTP 200 + `code=401` JSON |
| `POST /mcp` | `X-Internal-Token` 或未撤销的 `Authorization: Bearer <JWT>` | 标准 HTTP `401` + JSON-RPC error |
| `GET /metrics` | `Authorization: Bearer <MIGRATION_AUTH_INTERNAL_TOKEN>` | 标准 HTTP `401` |

全局 HTTP 响应自动附加安全头：`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: no-referrer`、`X-Service-Name`。

---

## 2. 非明文登录流程（Challenge-Response）

### Step 1：获取一次性挑战码

- **接口**：`GET /api/v1/auth/challenge`
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "nonce": "a1b2c3d4e5f60718293a4b5c6d7e8f90",
      "expires_in": 60
    }
  }
  ```
- **说明**：`nonce` 有效期 60 秒，使用一次即销毁，防止重放攻击。

### Step 2：客户端计算哈希并提交登录

客户端（React 前端与 `migration` CLI）不得传输明文密码，需按以下公式计算：

```text
pass_hash     = SHA256_HEX(username + ":" + password)
password_hash = SHA256_HEX(pass_hash + ":" + nonce)
```

- **接口**：`POST /api/v1/auth/login`
- **请求体**：
  ```json
  {
    "username": "admin",
    "nonce": "a1b2c3d4e5f60718293a4b5c6d7e8f90",
    "password_hash": "<64位小写十六进制SHA-256>"
  }
  ```
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "token": "eyJhbGciOiJIUzI1NiIs...",
      "username": "admin",
      "display_name": "System Administrator"
    }
  }
  ```
- **安全约束**：服务端拒绝携带明文 `password` 且缺少 `nonce`/`password_hash` 的请求（返回 `code=400`）。

---

## 3. 登出并即时撤销 JWT

- **接口**：`POST /api/v1/auth/logout`
- **请求头**：`Authorization: Bearer <JWT>`
- **行为**：服务端将当前 JWT 写入进程内撤销黑名单（与 `/mcp` 共享，自动按 `exp` 过期清理），登出后再次携带旧 JWT 将立即返回 `code=401`（`token has been revoked`）。

---

## 4. 查询当前登录用户

- **接口**：`GET /api/v1/auth/query_current_user`
- **请求头**：`Authorization: Bearer <JWT>`
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "username": "admin",
      "display_name": "System Administrator"
    }
  }
  ```
