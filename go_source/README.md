# Go-Source 直播后端重构（Go-Frame v2）

对应原 `live/`（PHP FastAdmin + ThinkPHP + MySQL + GatewayWorker）系统的 Go 重构。采用严格分层、规范可执行、安全优先的架构，逐阶段替代 PHP 服务端。

## 目录结构

```text
go_source/
├── cmd/main.go                  # 入口：启动校验、注册路由与定时任务、启动 Server
├── config.yaml                  # 全局配置（数据库/Redis/JWT/WebSocket 推流，密钥走环境变量）
├── .env.example                 # 本地环境变量模板（生产请勿提交）
├── api/common/{code.go,response.go}  # 统一错误码与 JSON 响应体
├── api/v1/{user,live,pay,admin,authcode,rank}.go   # 接口定义（Req/Res + g.Meta 路由元数据）
├── controller/v1/{user,live,pay,admin,auth}.go     # 控制器：参数获取/校验、调 logic、返回统一响应
├── service/v1/{user,live,pay,admin}.go             # 业务接口（interface），用于解耦与单元测试
├── logic/v1/{user,live,pay,admin,rank}.go          # 核心业务逻辑（事务、扣费、验签、幂等）
├── dao/{user,live_room,gift,gift_record,order}.go  # 数据访问层（封装 gdb 模型）
├── model/{entity,dto,vo}                  # 数据传输/视图对象（纯结构体，不含业务）
├── router/router.go                       # 路由注册（免鉴权 / 需鉴权 / 后台 / WebSocket 分组）
├── middleware/{auth,authWS,response,cors,logger,recovery,ratelimit,require_admin}.go
├── library/{token,pay,sms,tx,ws}          # JWT、支付验签、短信抽象、推流签发、WebSocket Hub
├── internal/config/security.go            # 生产环境安全配置启动校验
├── internal/task/order.go                 # 定时任务（超时订单关闭）
├── admin-web/                    # Vue3 管理后台（Vite+Naive UI+Pinia，对接 /api/v1/admin/*）
├── docs/{API.md,MIGRATION_SQL.md,PRODUCTION_CHECKLIST.md,REBUILD_PLAN.md}
├── Makefile · .golangci.yml · .gitignore · go.mod
```

## 分层规范（强制）

| 层级 | 职责 | 禁止做 |
|------|------|--------|
| api | 定义 Req/Res、`g.Meta`（path/method/tags）、字段校验 tag | 写业务逻辑、查数据库 |
| controller | 取参、参数校验、调用 logic、返回标准响应 | 写 SQL、写复杂业务 |
| service | 定义业务接口（interface） | 写实现、引入具体依赖 |
| logic | 业务编排、事务、调用 dao | 绕过 dao 直写 SQL |
| dao | 封装表操作（CRUD、查询条件） | 写业务判断、跨表复杂编排 |
| model/entity | 与表字段一一对应 | 含业务逻辑 |

依赖单向：`cmd → router → controller → logic → dao → model/entity`，禁止反向。

## 命名规范

- 目录与包名：全小写，如 `api/v1`, `model/entity`
- 文件名：小写下划线，如 `live_room.go`
- 变量/函数/结构体：驼峰，导出大写、私有小写
- 接口：以 `I` 开头，如 `ILive`, `IUser`
- DB 表/字段：小写下划线，如 `fa_live_room`, `room_id`, `created_at`

## 快速开始

```bash
cd /Users/macos/Documents/dev/Live/dev-live/go_source

cp .env.example .env   # 填写本地 DB/Redis/JWT/短信/推流密钥
go mod tidy
go run cmd/main.go
```

启动后生效路由示例：

```bash
curl -s 'http://localhost:8000/api/v1/user/info'   # 未登录 → {"code":401,...}
curl -s 'http://localhost:8000/api/v1/live/list'     # 需鉴权 → 401
curl -s 'http://localhost:8000/api/openapi.json'     # OpenAPI 3 文档
```

- Swagger UI：浏览器打开 `http://localhost:8000/swagger`
- 健康检查：`GET /healthz`、`GET /readyz`

## 生产部署前必须处理

请务必阅读 `docs/PRODUCTION_CHECKLIST.md`：

1. **轮换所有默认密钥**：`JWT_SECRET`（≥32 字节）、`PAY_SIGN_KEY`、`DB_PASS`、`ADMIN_PASSWORD`，禁止使用示例值。
2. **配置生产环境**：`APP_ENV=production`、`SMS_PROVIDER`（非 mock）、`TX_PUSH_DOMAIN/PLAY_DOMAIN/PUSH_KEY`。
3. **启动安全校验**：程序启动时 `internal/config.ValidateSecurity()` 会拒绝默认或缺失的生产安全变量。
4. **短信与推流**：当前短信为 `MockSender`（仅日志记录），生产必须替换 `library/sms.Sender` 为真实服务商。
5. **数据库迁移**：先在 staging 应用 `docs/MIGRATION_SQL.md`，建 `gift_record` 表、订单/用户唯一索引，核对 `fa_` 前缀。
6. **支付验签**：`library/pay` 为通用 MD5 模板，上线前须按渠道官方文档替换验签算法，并做沙箱重复回调并发测试。
7. **WebSocket 多节点**：当前 Hub 为单机内存，多实例需 Redis Pub/Sub 扩展。

## 管理后台前端

目录 `admin-web/`：Vue3 + Vite + Naive UI + Pinia，已对接登录/菜单/用户/订单/提现/礼物/直播间/系统参数/开奖。

```bash
cd admin-web && cp .env.example .env && npm install && npm run dev   # http://localhost:5173（/api 代到 :8000）
```

生产同域部署：`docker compose up -d --build` 后访问 `http://localhost:8080`（Nginx 托管前端并反代 `/api`、`/ws`、`/healthz`）。

## 自检命令

```bash
make check   # gofmt + go vet + go test
make build   # 编译 bin/go_server
make run     # 格式化+vet后启动
make test    # 运行全部单元测试（含 -race）
```

## 验收标准

- `gofmt -l .` 无输出、`go vet ./...` 通过、`go test ./... -race` 全绿、`go build ./...` 通过。
- 启动后所有接口路由正常注册，未登录访问需鉴权接口返回 `401`，后台接口普通用户返回 `403`。
- 生产环境下默认密钥导致启动失败。
