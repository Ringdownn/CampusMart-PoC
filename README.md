# CampusMart-PoC

校园二手交易平台。服务端为 Go 微服务架构，客户端为 Android 原生应用。

服务端调用链：**OpenResty 网关 → Hertz BFF → Kitex 业务服务 → Kitex 存储服务 → MySQL**，
服务注册发现使用 Nacos，异步事件走 RabbitMQ。

## 整体架构

```mermaid
flowchart TD
    App["Android 客户端"] -->|"HTTP :8080"| GW["Gateway<br/>OpenResty + Lua"]

    GW -->|"/ws"| MSW["message-service<br/>Hertz WebSocket Hub :8083"]
    GW -->|"其余全部"| BFF["campusmart_api<br/>Hertz BFF :8888"]

    BFF -->|"Kitex"| BIZ["业务服务层<br/>user / goods / notification / message<br/>trade / payment / wallet / search"]
    BIZ -->|"Kitex"| DAL["存储服务层<br/>7 个 *-storage，GORM"]
    DAL --> DB[("MySQL<br/>7 个独立库")]

    BIZ -.-> MQ[["RabbitMQ"]]
    MQ -.-> AI["ai-tagging<br/>Python CLIP"]
    AI -.-> MQ

    BIZ -.-> INFRA[("Redis / MinIO")]
    NACOS[("Nacos")] -.->|"注册发现"| BFF
    NACOS -.-> BIZ
    NACOS -.-> DAL
```

### 分层职责

| 层 | 技术 | 负责 | 不负责 |
| --- | --- | --- | --- |
| Gateway | OpenResty + `lua-resty-jwt` | 验 JWT 签名与过期、IP 过滤、路径白名单、注入 `X-User-Id` | 任何业务逻辑 |
| BFF | Hertz | 路由、RBAC 与会话校验、`Result`/`Page` 信封、multipart 解析、uid 透传 | 解析 JWT、直连数据库 |
| 业务服务 | Kitex | 业务编排、跨域 RPC 聚合、MQ 收发、MinIO/Redis | 鉴权、直连数据库 |
| 存储服务 | Kitex + GORM | 纯 DAL，只读写自己那一个库 | 业务逻辑 |

鉴权按层拆开：网关只回答「令牌真不真」，BFF 只回答「这个人能不能做这件事」，
Kitex 服务信任透传下来的 uid、完全不做鉴权。

网关进入 Lua 后**第一件事是清掉客户端自带的 `X-User-Id` / `X-User-Name`**，
验签通过后再由 Lua 重新写入，防止绕过网关伪造身份。

### 服务与端口

| 服务 | 业务层 | 存储层 | 说明 |
| --- | --- | --- | --- |
| gateway | 8080 | — | 对外唯一入口 |
| campusmart_api | 8888 | — | BFF |
| user | 9001 | 9101 | 登录注册、短信验证码、用户资料、头像 |
| goods | 9002 | 9102 | 商品、图片、点赞、收藏、文件代理 |
| notification | 9003 | 9103 | 系统通知 |
| message | 9004 + 8083 | 9104 | 9004 为 Kitex，8083 为 WebSocket |
| trade | 9005 | 9105 | 订单状态机、超时取消、事务型 outbox |
| payment | 9006 | 9106 | 支付宝沙箱、支付单、outbox |
| wallet | 9007 | 9107 | 钱包余额与流水 |
| search | 9008 | — | 自带 LevelDB，无独立存储层 |
| ai-tagging | — | — | Python，仅通过 RabbitMQ 交互 |

### 数据库拆分

一个 MySQL 实例内 7 个库，每个存储服务只连自己的库：

| 库 | 表 |
| --- | --- |
| `campusmart_user` | `user` |
| `campusmart_goods` | `goods` `picture` `goods_like` `goods_collection` |
| `campusmart_notification` | `notification` |
| `campusmart_message` | `message` |
| `campusmart_trade` | `orders` `order_events` `trade_outbox` |
| `campusmart_payment` | `payments` `payment_outbox` `alipay_account_binds` |
| `campusmart_wallet` | `user_wallets` `wallet_flows` |

原先的跨表 JOIN 改为业务层批量 RPC 聚合，避免 N+1：

- 商品列表的发布者昵称/头像 → `user-service.MGetUserBrief`
- 会话列表的对端资料与商品封面 → `MGetUserBrief` + `MGetGoodsBrief`
- 下单时读商品价格与卖家 → `goods-service.GetGoodsForOrder`

下单原本靠同事务内对 `goods` 行 `SELECT ... FOR UPDATE` 防重，分库后该行不在 trade 库，
改为 `orders` 表上的 generated column + 唯一索引兜并发：

```sql
active_goods_key BIGINT GENERATED ALWAYS AS
  (CASE WHEN status IN ('CREATED','PAID','SETTLED') THEN goods_id END) STORED,
UNIQUE KEY uk_active_goods (active_goods_key)
```

### 异步事件

exchange、routing key 与消息体沿用原有约定，因此 ai-tagging 无需改动。

| 事件 | 生产者 | 消费者 |
| --- | --- | --- |
| `payment.paid` | payment（outbox） | trade、wallet |
| `trade.order.settled` | trade（outbox） | wallet |
| `trade.order.payment.timeout` | trade（延迟队列死信） | trade |
| `index.update.base` | goods | search |
| `index.update.ai` | ai-tagging | search |
| `tagging.task` | search | ai-tagging |

## 项目结构

```text
CampusMart-PoC/
├── Android/                     Android 客户端
├── database generater/
│   ├── campusmart-build-database.sql   拆库前的单库脚本（保留作参考）
│   └── init/                    分库建表脚本，按文件名顺序执行
│       ├── 00-create-databases.sql
│       └── 01~07-campusmart_*.sql
├── deploy/
│   ├── nginx/                   边缘网关
│   │   ├── nginx.conf
│   │   ├── lua/auth.lua         JWT 验签 + IP 过滤 + 注入 X-User-Id
│   │   └── Dockerfile
│   └── docker/                  docker-compose.yml + .env.example
└── server/
    ├── go.work                  串起全部 module
    ├── idl/                     Thrift IDL，每域一对 xxx / xxx_storage
    ├── pkg/                     共享 module
    ├── script/                  gen_all.sh / build_all.sh / tidy_all.sh
    ├── campusmart_api/          Hertz BFF
    ├── <domain>-service/        Kitex 业务服务 ×8
    ├── <domain>-storage/        Kitex 存储服务 ×7
    └── ai-tagging/              Python CLIP 打标服务
```

### 共享 module `server/pkg`

| 包 | 作用 |
| --- | --- |
| `werror` | 错误码，接口对齐字节内部 werror，码表本地定义 |
| `bootstrap` | Kitex server/client 选项装配（含 Nacos） |
| `nacos` | 注册与发现 |
| `metainfo` | uid 在 Kitex 链路上的透传 |
| `mysql` `redis` `minio` `mq` | 基础设施客户端 |
| `jwt` `config` `logs` | 签发 token、环境变量、日志 |

### Kitex 服务布局

业务服务与存储服务同构，参考 CloudWeGo 服务的扁平布局：

```text
<service>/
├── main.go              起服务，init() 里装配依赖
├── handler.go           薄 RPC 适配层：调 core/handler，填 BaseResp
├── core/
│   ├── client/          基础设施客户端（mysql / redis / minio / rabbitmq）
│   ├── constdef/        常量与枚举
│   ├── handler/         单个 RPC 的入参出参处理
│   ├── model/           GORM 模型与领域结构
│   ├── rpc/             下游服务调用封装
│   ├── service/         业务逻辑；存储服务里就是 GORM 查询
│   ├── events/          MQ 消费者与 outbox 分发（仅 trade/payment/wallet）
│   └── util/            resp.go 等
├── kitex_gen/           生成代码
├── conf/kitex.yml
├── script/              bootstrap.sh + settings.py
├── build.sh
├── gen_kitex.sh
└── Dockerfile
```

### BFF 布局

```text
campusmart_api/
├── main.go              装配中间件与客户端
├── router_gen.go        register() 入口
├── router.go            手写路由表，按域分组
├── biz/
│   ├── handler/         HTTP handler，按域分包
│   ├── rpc/             下游 Kitex 客户端 + uid 透传
│   ├── middleware/      auth / cors / logs
│   └── util/            Result、Page、参数解析
└── kitex_gen/
```

## 关键约定

- **错误码**：统一 `pkg/werror`，`StatusCode()` / `Message()` / `WithCustomMessage()` / `Is()`；
  码表在 `pkg/werror/codes.go`，重复码值会 panic
- **存储层**：统一 GORM，显式写 `gorm:"column:..."` 标签（历史表是 `goodID`、`Nickname`
  这类 camelCase 列名，推断不出来）；建表交给 SQL 脚本，不用 `AutoMigrate`
- **IDL**：边缘结构体用 `(go.tag = 'json:"..."')` 锁定字段名。注意 thriftgo 会给以
  `Result` 结尾的字段加 `_` 后缀，因此统一改用 `Info` 命名
- **对外接口保持不变**：响应体仍是 `{"code":200,"message":"成功","data":...}`，
  分页体仍是 `{"records":[],"total":0,"size":0,"current":0,"pages":0}`；
  路径与历史拼写全部保留，含 `PUT /app/goods/deleteById`、表单字段 `GoodID`、
  `lastestMessage` 等
