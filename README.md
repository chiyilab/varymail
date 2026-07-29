# VarYMail - 企业级邮件管理平台

> 现代化前后端分离项目 · Vue 3 + Go + PostgreSQL

## 🏗️ 项目结构

```
vue-go-app/
├── frontend/          # Vue 3 + Vite 前端
│   ├── src/
│   │   ├── api/           # Axios API 封装
│   │   ├── layouts/       # 布局组件（Landing / Admin）
│   │   ├── router/        # Vue Router
│   │   ├── stores/        # Pinia 状态管理
│   │   └── views/         # 页面组件
│   │       ├── Home.vue       # 官网首页
│   │       ├── Features.vue   # 功能特性页
│   │       ├── Dashboard.vue  # 管理后台首页
│   │       └── Users.vue      # 用户管理
│   └── vite.config.js     # 含 API 代理配置
│
└── backend/           # Go + Gin 后端
    ├── cmd/main.go        # 程序入口
    ├── internal/
    │   ├── config/        # 配置加载
    │   ├── database/      # PostgreSQL 连接
    │   ├── handler/       # HTTP 处理器
    │   ├── middleware/    # CORS 中间件
    │   ├── model/         # 数据模型
    │   └── router/        # 路由注册
    └── .env.example
```

## 🚀 快速启动

### 1. 启动后端

```bash
# 进入后端目录
cd backend

# 复制并配置环境变量
cp .env.example .env
# 编辑 .env，填写 PostgreSQL 连接信息

# 创建 PostgreSQL 数据库
# CREATE DATABASE vue_go_app;

# 运行后端（自动迁移数据库）
go run ./cmd/main.go

# ✅ Server running on http://localhost:8080
```

### 2. 启动前端

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev

# ✅ http://localhost:5173
```

## 📡 API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/health` | 健康检查 |
| GET | `/api/stats` | 统计数据 |
| GET | `/api/users` | 用户列表（支持分页/搜索）|
| POST | `/api/users` | 创建用户 |
| GET | `/api/users/:id` | 获取单个用户 |
| PUT | `/api/users/:id` | 更新用户 |
| DELETE | `/api/users/:id` | 删除用户 |

## 🎨 页面路由

| 路由 | 页面 | 说明 |
|------|------|------|
| `/` | 官网首页 | Hero、功能、定价、CTA |
| `/features` | 功能特性 | 详细功能介绍、版本对比 |
| `/dashboard` | 管理后台 | 数据统计、图表 |
| `/users` | 用户管理 | CRUD、搜索、分页 |

## 🔧 技术栈

**前端**
- Vue 3 (Composition API)
- Vite 5
- Vue Router 4
- Pinia
- Naive UI
- Axios

**后端**
- Go 1.21+
- Gin Web Framework
- GORM
- PostgreSQL
- godotenv

## ⚙️ 环境变量

```env
# 服务器
PORT=8080

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=your_password
DB_NAME=vue_go_app
DB_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASS=
REDIS_DB=0

# JWT 密钥（生产环境务必设置为 32 字符以上的随机字符串；
# 未设置时每次启动随机生成，重启后所有登录态失效）
JWT_SECRET=change-me-in-production

# 邮箱凭据加密密钥（可选，任意字符串，经 SHA-256 派生 AES-256 密钥；
# 未设置时使用内置默认密钥。注意：更换密钥后旧密文无法解密）
MAILBOX_ENC_KEY=
```
