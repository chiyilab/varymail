# VarYMail Frontend

VarYMail 邮箱取件权销售平台的前端应用，基于 Vue 3 + Vite，包含用户端页面、管理后台、支付弹窗、邮件实时推送与 API 文档页。

## 技术栈

- Vue 3（Composition API）
- Vite 8
- Vue Router 4
- Pinia 4
- Naive UI
- Axios
- DOMPurify
- qrcode

## 本地开发

```bash
npm install
npm run dev
```

默认访问地址：`http://localhost:5174`

开发服务器会将 `/api/*` 代理到 `http://localhost:8080`，请先启动后端服务。

## 构建

```bash
npm run build
```

构建产物输出到 `frontend/dist`。如果需要由 Go 后端直接托管 SPA，请将该目录复制为 `backend/dist`，然后从 `backend` 目录启动后端；也可以使用 Nginx 等反向代理分别托管前端与 `/api` 接口。

## 目录说明

```text
src/
├── api/          # Axios API 封装
├── assets/       # 图片与图标资源
├── components/   # 通用组件
├── layouts/      # Landing / Admin 布局
├── router/       # 路由与登录 / 管理员守卫
├── stores/       # Pinia 状态
├── utils/        # JWT、SSE、消息、金额、HTML 消毒工具
└── views/        # 用户端与管理后台页面
```

完整项目说明、后端启动方式、环境变量与 API 列表见仓库根目录 `README.md`。
