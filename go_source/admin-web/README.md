# LiveOps 运营后台（Vue3 前端）

对接 GoFrame 直播后端 `/api/v1/*`，供管理端使用。

## 技术栈
- Vue 3.5 + TypeScript
- Vite（单体，直接运行）
- Pinia（状态管理）
- Naive UI（UI 组件）
- Vue Router（hash 模式，无需二级目录）

## 本地启动

```bash
cd admin-web
cp .env.example .env   # 如需，改 VITE_PROXY_TARGET
npm install            # 或 pnpm install
npm run dev            # http://localhost:5173
```

开发模式下 Vite 会把 `/api/*` 代理到 `http://127.0.0.1:8000`（由 `VITE_PROXY_TARGET` 控制），无需手动处理 CORS。

## 与后端的对接约定

| 功能 | 后端接口 | 备注 |
|------|----------|------|
| 管理登录 | `POST /api/v1/admin/login` | 凭据来自环境变量 `ADMIN_USERNAME`/`ADMIN_PASSWORD` |
| 当前管理员 | `GET /api/v1/admin/profile` | 返回 `username`、`role` |
| 动态菜单 | `GET /api/v1/admin/menus` | 驱动左侧导航，前端按 `order` 排序 |
| 用户/封禁 | `GET/PUT /api/v1/admin/users/...` | |
| 订单 | `GET /api/v1/admin/orders` | |
| 提现审核 | `GET/PUT /api/v1/admin/withdraws/...` | 拒绝会退回冻结余额 |
| 礼物 | `GET/POST/PUT /api/v1/admin/gifts/...` | |
| 直播间/关播 | `GET/PUT /api/v1/admin/rooms/...` | |
| 系统参数 | `GET/PUT /api/v1/admin/configs/...` | |
| 游戏开奖 | `POST /api/v1/admin/game/round/open` | 与 `bet_type === result` 结算 |
| 操作审计 | `GET /api/v1/admin/audit-logs` | 管理端 POST/PUT/DELETE 操作记录 |

所有请求携带 `Authorization: Bearer <token>`；后端响应体为 `{ code, message, data }`，`code===0` 为成功；`401/7001` 会自动清 token 并跳转登录。

## 构建与部署

```bash
npm run build   # 生成 dist/
npm run preview # 本地预览
```
生产建议将 `dist/` 与后端同域部署，Nginx 将 `/api` 反代到 `:8000`，并设置 `CORS_ALLOW_ORIGINS`（或同源部署即可避免跨域）。

## 约定的目录结构

```
admin-web/
├── src/
│   ├── main.ts            # 入口：pinia/naive-ui/router
│   ├── App.vue            # 根：n-config-provider + message/dialog provider
│   ├── layout/index.vue   # 后台布局：侧边栏菜单由 /admin/menus 驱动
│   ├── service/api.ts     # 统一 HTTP 接口（axios，已对齐 {code,message,data}）
│   ├── store/auth.ts      # 登录/token/profile/menus
│   ├── router/index.ts    # 路由守卫（需 token，跳转 /login）
│   ├── utils/request.ts   # axios 拦截器：code===0 返回 data，401 跳转
│   └── views/             # 登录、仪表盘、用户、订单、提现、礼物、直播间、参数、游戏开奖
├── vite.config.ts         # /api 反代 + @ 路径别名
└── .env.example
```

## 下一步建议

- 若前后端非同源部署，设置后端环境变量 `CORS_ALLOW_ORIGINS`（逗号分隔允许源，如 `https://admin.example.com`）。
- 若需要后端动态菜单/权限粒度，可在 `GET /api/v1/admin/menus` 返回真实权限项，前端只做白名单展示。

## Docker Compose 部署

项目根目录执行：

```bash
cp .env.example .env
# 在 .env 中填写 DB_ROOT_PASS、DB_PASS、JWT_SECRET（至少 32 字节）、PAY_SIGN_KEY、ADMIN_PASSWORD、推流参数
# 同源部署无需填写 CORS_ALLOW_ORIGINS；如前置域名跨域，设置为 https://admin.example.com

docker compose up -d --build
```

- 管理后台：`http://localhost:8080`
- API 健康检查：`http://localhost:8080/healthz`（如需暴露，可在 nginx 增加 healthz 代理）
- API 文档：`http://localhost:8080/api/openapi.json`

## 接口类型（OpenAPI 自动生成）

后端已内置 OpenAPI 3（`GET /api/openapi.json`）。前端类型由 `openapi.json` 生成到 `src/types/api.d.ts`：

```bash
# 1) 启动后端（默认 :8000）后，拉取最新规范
curl -s http://localhost:8000/api/openapi.json -o openapi.json
# 2) 生成 TS 类型
npm run gen:api
```

`src/types/api.d.ts` 为自动生成文件（勿手改），可作为请求/响应强类型的单一来源。
