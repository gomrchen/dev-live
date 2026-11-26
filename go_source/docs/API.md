# API 接口清单

基础前缀：`/api/v1`。统一响应体：`{"code":0,"message":"success","data":{...}}`（code=0 成功，非 0 失败）。

鉴权：需鉴权接口需携带 `Authorization: Bearer <token>`。

自动生成文档（GoFrame 从 api/v1 结构体推导 OpenAPI 3）：
- OpenAPI JSON：`GET /api/openapi.json`
- Swagger UI：`GET /swagger`

## 认证（免鉴权）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/user/login` | 用户名/手机号 + 密码登录 |
| POST | `/api/v1/user/register` | 用户名注册 |
| POST | `/api/v1/user/send-code` | 发送短信验证码（开发模式模拟发送；正式环境必须接短信服务商） |
| POST | `/api/v1/user/code-login` | 手机号验证码登录；新手机号自动注册 |

## 用户（需鉴权）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/user/info` | 当前登录用户信息 |

## 直播（需鉴权）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/live/list` | 直播间列表 |
| GET | `/api/v1/live/info` | 直播间详情 |
| GET | `/api/v1/live/enter` | 进入直播间（返回 ws_url） |
| POST | `/api/v1/live/open` | 开播（返回推/拉流地址） |
| POST | `/api/v1/live/close` | 关播 |
| GET | `/api/v1/live/gift-list` | 礼物列表 |
| POST | `/api/v1/live/send-gift` | 送礼（事务扣币 + 写 gift_record + 广播） |
| POST | `/api/v1/live/danmu` | 发送弹幕（广播） |
| GET | `/api/v1/live/rank` | 房间送礼贡献榜 |

## 游戏（需鉴权）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/game/login` | 第三方游戏登录，返回登录令牌与入口地址 |
| POST | `/api/v1/game/transfer` | 钱包与游戏额度相互转换（事务扣减 + 第三方划转占位） |
| GET | `/api/v1/game/bets` | 游戏投注记录列表 |
| POST | `/api/v1/game/bet` | 游戏下注（锁定余额，待开奖） |

## 钱包（需鉴权）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/wallet/info` | 钱包余额 |
| GET | `/api/v1/wallet/records` | 收支明细 |
| POST | `/api/v1/wallet/withdraw` | 提现申请（余额不足拒绝，已冻结） |

## 支付

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/api/v1/pay/recharge` | 是 | 充值下单（当前渠道参数为占位，需接支付商） |
| POST | `/api/v1/pay/notify` | 否 | 回调验签、幂等、金额校验、事务入账（需按渠道替换签名规则） |

## 后台管理（需管理员 JWT role=admin）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/admin/login` | 管理员登录（凭据来自环境变量 `ADMIN_USERNAME`/`ADMIN_PASSWORD`，无公开注册） |
| GET | `/api/v1/admin/users` | 用户列表 |
| PUT | `/api/v1/admin/users/{id}/status` | 封禁/解封用户（1 正常，2 禁用） |
| GET | `/api/v1/admin/orders` | 订单列表 |
| GET | `/api/v1/admin/withdraws` | 提现列表 |
| PUT | `/api/v1/admin/withdraws/{withdraw_no}/review` | 审核（同意扣款生效；拒绝退回冻结余额） |
| GET | `/api/v1/admin/configs` | 系统参数列表 |
| PUT | `/api/v1/admin/configs/{config_key}` | 设置系统参数（插入或更新） |
| GET | `/api/v1/admin/gifts` | 礼物列表 |
| POST | `/api/v1/admin/gifts` | 新增礼物 |
| PUT | `/api/v1/admin/gifts/{gift_id}/status` | 礼物上下架（1 上架 2 下架） |
| GET | `/api/v1/admin/rooms` | 直播间列表 |
| PUT | `/api/v1/admin/rooms/{room_id}/close` | 强制关播 |
| POST | `/api/v1/admin/game/round/open` | 游戏开奖与结算 |
| GET | `/api/v1/admin/audit-logs` | 管理端写操作审计（需先应用审计表迁移） |

> 管理员登录凭据仅由服务端环境变量控制；上线前应改为管理员登录表 + 令牌撤销与短期限，不要让前端/客户端自行指定 `role=admin`。

## WebSocket

| 协议 | 路径 | 说明 |
|------|------|------|
| WS | `/ws` | 实时通道，握手需 JWT；单机默认内存 Hub，多节点启用 `WS_BUS=redis` 跨节点广播 |

客户端消息：

```json
{"type":"join","room_id":1001}
{"type":"danmu","room_id":1001,"data":{"content":"hello"}}
{"type":"ping"}
```

服务端消息类型：`enter`、`danmu`、`gift`、`close`、`pong`。

## 定时任务

- 每 5 分钟将创建超过 30 分钟且未支付的订单置为关闭状态。
- 任务幂等，可重复执行；需在生产环境配置单实例调度或分布式锁，避免多副本重复扫描。

## 支付回调返回约定

回调接口返回统一 JSON，业务结果在 `data.code`：`SUCCESS` 表示入账成功，`FAIL` 表示验签/校验失败（渠道据此重试或停止）。

## 参数校验约定

- 请求结构体（`api/v1/*.go`）只使用可靠的标签：`required`（存在性）、`in:`（枚举）、`min:` 的字符串语义。
- **数值范围（>0、区间、上限）在 `logic/v1` 层显式校验**，例如 `if req.Amount == 0 { return ErrInvalidParam }`。
  原因：GoFrame v2.10 对 `uint` 字段的 `gt:0`/`min:1` 规则不可靠（会误判），故统一下沉到业务逻辑层，并配套集成测试覆盖 0 值/边界。
- 统一返回体 `{code,message,data}`，`code=0` 成功；参数类错误使用 `CodeInvalidParam(2)`。
