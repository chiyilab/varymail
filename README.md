# VarYMail

> 邮箱取件权销售平台：管理员导入 Outlook / Microsoft 邮箱并配置目标服务，用户只为需要的服务购买取件权，通过网页或 API 拉取邮件与验证码。

VarYMail 是一个面向邮箱取件权销售场景的前后端分离项目，前端使用 Vue 3 + Vite，后端使用 Go + Gin，数据存储使用 PostgreSQL，登录态与热点数据缓存使用 Redis。

## ✨ 核心功能

### 用户端

- 邮箱注册、登录、找回密码，邮箱验证码与注册开关可在后台配置
- 首个注册账号自动成为管理员；账号单点登录，新登录会挤下线旧会话
- 按服务购买邮箱取件权，库存实时统计，余额不足时阻止下单
- 按服务锁定发件人查看邮件列表、完整正文，并通过 SSE 接收新邮件推送
- 使用服务配置的验证码正则提取最新验证码
- 在线充值（易支付微信 / 支付宝）、继续支付、支付结果长轮询与订单查询
- 用户设置、修改密码、API Key 生成与重置、公告已读状态
- API 文档页，便于自动化脚本对接

### 管理后台

- 仪表盘统计、用户管理、后台充值、订单与购买记录查询
- Outlook 邮箱批量导入、删除、批量删除、凭据验证与半小时周期分批验活
- 邮箱邮件预览、按发件人过滤、单封正文查看、导入 / 验活状态 SSE 推送
- 服务管理：名称、Logo、发件地址、验证码提取正则、上下架与库存状态
- 系统设置：站点信息、公告、价格、注册策略、SMTP、易支付、支付渠道与最低充值金额
- 图片上传（png / jpg，最大 2MB），用于站点与服务 Logo

### 平台能力

- 通过 Microsoft Graph API 使用 `client_id + refresh_token` 拉取邮箱邮件（含垃圾箱等文件夹）
- 邮箱凭据、SMTP 密码、支付密钥使用 AES-256-GCM 加密后落库
- API Key 使用 SHA-256 哈希存储；JWT 24 小时有效，签发 2 小时后自动续签
- 服务列表与系统设置使用 Redis 缓存，数据库为最终数据源
- 上传图片会迁移 / 保存到后端 `static/images` 并通过 `/static` 访问

## 🔧 技术栈

**前端**

- Vue 3（Composition API）
- Vite 8
- Vue Router 4
- Pinia 4
- Naive UI
- Axios
- DOMPurify
- qrcode

**后端**

- Go 1.25
- Gin Web Framework
- GORM
- PostgreSQL
- Redis / go-redis
- JWT
- Microsoft Graph API
- godotenv

## 🏗️ 项目结构

```text
varymail/
├── frontend/                    # Vue 3 + Vite 前端
│   ├── src/
│   │   ├── api/                 # Axios API 封装
│   │   ├── assets/              # 图片与图标资源
│   │   ├── components/          # 通用组件（支付弹窗、分页、选择器等）
│   │   ├── layouts/             # Landing / Admin 布局
│   │   ├── router/              # Vue Router 与路由守卫
│   │   ├── stores/              # Pinia 状态管理
│   │   ├── utils/               # JWT、SSE、消息、金额、消毒工具
│   │   └── views/               # 用户端与管理后台页面
│   ├── index.html
│   ├── package.json
│   └── vite.config.js           # 开发服务器端口与 API 代理
│
└── backend/                     # Go + Gin 后端
    ├── cmd/main.go              # 程序入口
    ├── internal/
    │   ├── auth/                # JWT 签发、校验、续签与注销
    │   ├── config/              # 环境变量加载
    │   ├── database/            # PostgreSQL / Redis 连接与迁移
    │   ├── handler/             # HTTP 处理器
    │   ├── mail/                # SMTP 邮件发送
    │   ├── mailfetch/           # Microsoft Graph 取件
    │   ├── middleware/          # CORS、JWT / API Key / 管理员鉴权
    │   ├── model/               # GORM 数据模型
    │   ├── pay/                 # 易支付下单、验签与支付结果 Hub
    │   ├── router/              # 路由注册
    │   ├── secretbox/           # AES-GCM 加密与令牌哈希
    │   ├── service/             # 服务列表存储与缓存
    │   └── setting/             # 系统设置存储与缓存
    ├── .env.example
    ├── go.mod
    └── go.sum
```

## 🚀 快速启动

### 环境要求

- Go 1.25+
- Node.js 20+ 与 npm
- PostgreSQL
- Redis（登录态依赖 Redis；未连接时后端可以启动，但无法正常创建 JWT 会话）

### 1. 准备数据库

创建 PostgreSQL 数据库（数据库名需与 `DB_NAME` 一致）：

```sql
CREATE DATABASE vue_go_app;
```

### 2. 启动后端

```bash
cd backend

# Linux / macOS
cp .env.example .env
# Windows PowerShell
# copy .env.example .env

# 编辑 .env，填写 PostgreSQL、Redis、JWT_SECRET、MAILBOX_ENC_KEY
go mod download
go run ./cmd/main.go
```

后端默认监听：`http://localhost:8080`

首次启动会自动执行数据库迁移。第一个注册的账号会自动成为管理员。

### 3. 启动前端

```bash
cd frontend
npm install
npm run dev
```

前端开发服务器默认监听：`http://localhost:5174`

Vite 已配置代理：

- `/api/*` → `http://localhost:8080`

## 📦 生产构建

前端构建：

```bash
cd frontend
npm run build
```

后端会在启动工作目录下查找 `./dist` 并托管 SPA。若要由 Go 后端直接托管前端，请将 `frontend/dist` 复制为 `backend/dist`，然后从 `backend` 目录启动服务：

```bash
cd backend
go build -o server ./cmd/main.go
./server
```

也可以使用 Nginx 等反向代理分别托管前端静态文件与 `/api` 后端接口。生产环境请务必：

- 使用固定且足够随机的 `JWT_SECRET`（建议 32 字符以上）
- 配置 `MAILBOX_ENC_KEY`；已有密文数据后不要随意更换，否则旧数据无法解密
- 配置后台「系统设置」中的站点 URL、SMTP 与易支付参数
- 使用 HTTPS，并正确配置反向代理

## ⚙️ 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 后端监听端口 |
| `DB_HOST` | `localhost` | PostgreSQL 主机 |
| `DB_PORT` | `5432` | PostgreSQL 端口 |
| `DB_USER` | `postgres` | PostgreSQL 用户 |
| `DB_PASS` | `postgres` | PostgreSQL 密码 |
| `DB_NAME` | `vue_go_app` | PostgreSQL 数据库名 |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL 模式 |
| `REDIS_HOST` | `localhost` | Redis 主机 |
| `REDIS_PORT` | `6379` | Redis 端口 |
| `REDIS_PASS` | 空 | Redis 密码 |
| `REDIS_DB` | `0` | Redis 数据库编号 |
| `JWT_SECRET` | 随机生成 | JWT 签名密钥；未配置时重启后所有登录态失效 |
| `MAILBOX_ENC_KEY` | 内置默认密钥 | 邮箱凭据等敏感字段加密密钥，经 SHA-256 派生 AES-256 密钥 |

SMTP、易支付、站点信息、注册策略、公告与价格等运行时配置不在 `.env` 中，而是在管理后台「系统设置」中维护，并保存到数据库 / Redis 缓存。

## 🔐 鉴权方式

除公开接口外，请求需要携带 Bearer 凭证：

```http
Authorization: Bearer <JWT 或 API_KEY>
```

- JWT：登录 / 注册后返回，有效期 24 小时；签发超过 2 小时后自动续签，新 token 通过 `X-New-Token` 响应头返回
- API Key：在「用户设置」中生成，格式为 18 位大写字母与数字，适合脚本和自动化调用
- `GET /api/my/purchases/:id/code` 仅允许 API Key 访问
- 我的取件权列表与网页取件明细接口仅允许 JWT 访问；具体限制见下方接口表

统一响应格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

## 📡 API 接口

### 公开与认证接口

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/api/health` | 无 | 健康检查 |
| GET | `/api/site-config` | 无 | 公开站点配置（不含敏感项） |
| GET | `/api/shop/showcase` | 无 | 首页服务橱窗 |
| POST | `/api/auth/send-code` | 无 | 发送注册 / 重置密码邮箱验证码 |
| POST | `/api/auth/register` | 无 | 注册；首个账号自动成为管理员 |
| POST | `/api/auth/login` | 无 | 登录，新登录会挤下线旧会话 |
| POST | `/api/auth/reset-password` | 无 | 通过邮箱验证码重置密码 |
| POST | `/api/auth/logout` | JWT / API Key | 退出登录 |
| GET | `/api/auth/me` | JWT / API Key | 当前登录用户 |
| GET | `/api/pay/notify` | 支付平台回调 | 易支付异步通知 |

### 当前用户与充值

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| PUT | `/api/me/password` | JWT / API Key | 修改密码 |
| GET | `/api/me/apikey` | JWT / API Key | 获取 API Key（首次访问自动生成） |
| POST | `/api/me/apikey` | JWT / API Key | 重新生成 API Key，旧 Key 立即失效 |
| GET | `/api/me/notice` | JWT / API Key | 当前公告与已读状态 |
| POST | `/api/me/notice/seen` | JWT / API Key | 标记公告已读 |
| GET | `/api/my/orders` | JWT / API Key | 我的充值订单 |
| POST | `/api/pay/orders` | JWT / API Key | 创建在线充值订单 |
| GET | `/api/pay/orders/:orderNo` | JWT / API Key | 查询在线充值订单 |
| POST | `/api/pay/orders/:orderNo/continue` | JWT / API Key | 继续支付 / 重新下单 |
| GET | `/api/pay/orders/:orderNo/wait` | JWT / API Key | 长轮询等待支付结果 |

### 用户端商城与取件

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/api/shop/services` | JWT / API Key | 可购服务列表与取件单价 |
| POST | `/api/my/purchases` | JWT / API Key | 购买指定服务的取件权 |
| GET | `/api/my/purchases` | JWT | 我的取件权列表 |
| GET | `/api/my/purchases/:id/messages` | JWT | 所购邮箱邮件列表（发件人由后端锁定） |
| GET | `/api/my/purchases/:id/messages/:msgId` | JWT | 查看单封完整邮件 |
| GET | `/api/my/purchases/:id/stream` | JWT / API Key | SSE 实时新邮件推送 |
| GET | `/api/my/purchases/:id/code` | API Key | 获取最新验证码；无邮件时返回空对象 |

### 管理后台接口

以下接口均要求登录用户具备管理员角色。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/stats` | 用户统计 |
| GET | `/api/dashboard` | 仪表盘统计 |
| GET / PUT | `/api/settings` | 获取 / 更新系统设置 |
| POST | `/api/settings/test-mail` | 使用已保存 SMTP 配置发送测试邮件 |
| GET / POST | `/api/users` | 用户列表 / 创建用户 |
| GET / PUT / DELETE | `/api/users/:id` | 用户详情 / 更新 / 删除 |
| POST | `/api/users/:id/recharge` | 后台充值 |
| GET | `/api/orders` | 全部充值订单 |
| GET | `/api/purchases` | 取件权购买记录 |
| GET / POST | `/api/services` | 服务列表 / 新建服务 |
| PUT / DELETE | `/api/services/:id` | 更新 / 删除服务 |
| GET | `/api/mailboxes` | 邮箱分页列表 |
| POST | `/api/mailboxes/import` | 批量导入 Outlook 邮箱凭据 |
| GET | `/api/mailboxes/status-stream` | SSE 推送导入 / 验活状态 |
| POST | `/api/mailboxes/batch-delete` | 批量删除邮箱 |
| DELETE | `/api/mailboxes/:id` | 删除邮箱 |
| GET | `/api/mailboxes/:id/services` | 某邮箱已开通服务详情 |
| GET | `/api/mailboxes/:id/messages` | 管理端查看邮箱邮件列表 |
| GET | `/api/mailboxes/:id/stream` | 管理端 SSE 实时新邮件推送 |
| GET | `/api/mailboxes/:id/messages/:msgId` | 管理端查看单封完整邮件 |
| POST | `/api/upload` | 上传 png / jpg 图片，最大 2MB |

更详细的自动化对接示例（服务列表、购买取件权、获取验证码与错误码）可在站点内访问 `/api-docs`。

## 🎨 页面路由

### 用户端

| 路由 | 页面 |
|------|------|
| `/` | 官网首页 / 服务橱窗 |
| `/mail` | 购买取件权与取件 |
| `/recharge` | 在线充值 |
| `/orders` | 我的订单 |
| `/settings` | 用户设置与 API Key |
| `/api-docs` | API 文档 |

### 管理后台

| 路由 | 页面 |
|------|------|
| `/dashboard` | 数据仪表盘 |
| `/users` | 用户管理 |
| `/admin/services` | 服务管理 |
| `/admin/mailboxes` | 邮箱管理 |
| `/admin/orders` | 充值订单管理 |
| `/admin/purchases` | 购买记录管理 |
| `/admin/settings` | 系统设置 |

## 🗃️ 主要数据模型

- `User`：用户、角色、状态、余额、API Key 哈希、最近登录信息、公告已读哈希
- `Mailbox`：Outlook 邮箱、加密后的凭据、有效性状态、验活周期、已开通服务
- `Service`：服务名称、Logo、发件地址、验证码正则、上下架与库存状态
- `Purchase`：用户购买的取件权；`(mailbox_id, service_name)` 唯一，避免同邮箱同服务重复出售
- `RechargeOrder`：后台 / 在线充值订单、支付渠道、支付状态与过期时间
- `Setting`：系统设置 JSON KV 存储

## ⚠️ 运维注意事项

- `MAILBOX_ENC_KEY` 应在首次写入敏感数据前配置；更换密钥会导致历史密文无法解密
- Redis 故障时服务列表 / 系统设置会回源数据库，但 JWT 单点登录能力依赖 Redis
- 邮箱验活只会把明确鉴权失败的邮箱标记为失效，普通网络错误不会直接杀死邮箱
- 后端仅信任 `127.0.0.1` 代理传来的转发头；部署在反向代理后时请按实际拓扑检查客户端 IP 获取方式
- 上传接口只允许 png / jpg；SVG 因可内嵌脚本不允许通过上传接口写入
