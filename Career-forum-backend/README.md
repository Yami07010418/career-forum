# Bluebell

基于 Go + Gin 框架开发的社区论坛后端，提供用户注册登录、帖子发布、社区浏览、投票排行等核心功能。

## 技术栈

| 组件 | 库/版本 |
|---|---|
| Web 框架 | Gin v1.10 |
| 数据库 | MySQL + sqlx |
| 缓存 | Redis (go-redis v9) |
| 认证 | JWT (golang-jwt v4) |
| 日志 | Zap + Lumberjack |
| 配置 | Viper |
| ID 生成 | 雪花算法 (snowflake) |
| 接口文档 | Swagger (swaggo) |
| 热重载 | Air |
| Go 版本 | 1.24.2 |

---

## 项目结构

```
bluebell/
├── main.go                  # 启动入口
├── config.yaml              # 配置文件
├── Makefile                 # 构建脚本
├── .air.conf                # Air 热重载配置
│
├── settings/                # 配置加载（viper）
├── logger/                  # 日志初始化 + Gin 中间件
├── routes/                  # 路由注册
├── middlewares/             # JWT 认证中间件
│
├── controller/              # 控制层：参数绑定、校验、响应封装
│   ├── user.go              # 注册、登录
│   ├── post.go              # 帖子增删查、排行榜
│   ├── community.go         # 社区列表、详情
│   ├── vote.go              # 投票
│   ├── request.go           # 分页参数解析
│   ├── response.go          # 统一响应封装
│   ├── code.go              # 业务错误码定义
│   └── validator.go         # 校验器翻译（中文）
│
├── logic/                   # 业务逻辑层
│   ├── user.go              # 注册/登录逻辑
│   ├── Post.go              # 帖子逻辑（聚合数据、排序）
│   ├── community.go         # 社区逻辑
│   └── vote.go              # 投票逻辑
│
├── dao/
│   ├── mysql/               # MySQL 数据访问层
│   │   ├── mysql.go         # 连接初始化
│   │   ├── user.go          # 用户增删查
│   │   ├── Post.go          # 帖子增删查
│   │   ├── community.go     # 社区查询
│   │   └── error_code.go    # 数据库错误定义
│   └── redis/               # Redis 数据访问层
│       ├── redis.go         # 连接初始化
│       ├── keys.go          # Key 常量定义
│       ├── post.go          # 帖子 ZSet 操作（时间/分数排序）
│       └── vote.go          # 投票逻辑（分数计算）
│
├── models/                  # 数据模型
│   ├── user.go
│   ├── Post.go
│   ├── community.go
│   ├── params.go            # 请求参数结构体
│   └── create_table.sql     # 建表 SQL
│
├── pkg/
│   ├── pkg.go               # 雪花算法 ID 生成
│   └── jwt/jwt.go           # JWT 生成与解析
│
└── docs/                    # Swagger 自动生成文档
```

---

## 快速开始

### 前置条件

- Go 1.24+
- MySQL 5.7+
- Redis 6+

### 1. 初始化数据库

```sql
CREATE DATABASE bluebell DEFAULT CHARACTER SET utf8mb4;
USE bluebell;
```

执行 `models/create_table.sql` 中的建表语句。

### 2. 修改配置文件

编辑 `config.yaml`，填写你本地的数据库和 Redis 连接信息：

```yaml
name: "bluebell"
mode: "dev"        # dev | release
port: 8081

mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "your_password"
  dbname: "bluebell"

redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  db: 0
```

### 3. 运行项目

```bash
# 安装依赖
go mod tidy

# 直接运行（需传入配置文件路径）
go run main.go config.yaml

# 使用 Air 热重载（开发推荐）
air

# 编译后运行
go build -o bluebell.exe .
./bluebell.exe config.yaml
```

### 4. 查看接口文档

启动后访问：[http://127.0.0.1:8081/swagger/index.html](http://127.0.0.1:8081/swagger/index.html)

---

## API 列表

所有接口均以 `/api/v1` 为前缀。

需要认证的接口，请求头须携带：
```
Authorization: Bearer <token>
```

### 用户

| 方法 | 路径 | 是否需要认证 | 说明 |
|---|---|---|---|
| POST | `/api/v1/sign` | 否 | 用户注册 |
| POST | `/api/v1/login` | 否 | 用户登录，返回 JWT Token |

**注册请求体**
```json
{
  "username": "张三",
  "password": "123456",
  "rePassword": "123456"
}
```

**登录返回**
```json
{
  "code": 1000,
  "msg": "success",
  "data": {
    "user_id": "123456789",
    "user_name": "张三",
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

---

### 社区

| 方法 | 路径 | 是否需要认证 | 说明 |
|---|---|---|---|
| GET | `/api/v1/community` | 是 | 获取所有社区列表 |
| GET | `/api/v1/community/:id` | 是 | 获取指定社区详情 |

---

### 帖子

| 方法 | 路径 | 是否需要认证 | 说明 |
|---|---|---|---|
| POST | `/api/v1/post` | 是 | 发布帖子 |
| GET | `/api/v1/post/:id` | 是 | 获取帖子详情 |
| GET | `/api/v1/posts/` | 是 | 帖子列表（MySQL分页） |
| GET | `/api/v1/posts2` | 是 | 帖子列表（按时间/分数排序，支持社区过滤） |
| GET | `/api/v1/hotposts` | 是 | 热帖榜（总票数最高前5） |
| GET | `/api/v1/recentlyhotposts` | 是 | 近期热帖榜 |

**发布帖子请求体**
```json
{
  "title": "帖子标题",
  "content": "帖子内容",
  "community_id": 1
}
```

**`/posts2` 查询参数**

| 参数 | 类型 | 说明 | 示例 |
|---|---|---|---|
| `page` | int | 页码，默认 1 | `1` |
| `size` | int | 每页数量，默认 10 | `10` |
| `order` | string | 排序方式：`time` 或 `score` | `score` |
| `community_id` | int | 社区 ID，不传则查全部 | `2` |

示例：`GET /api/v1/posts2?page=1&size=10&order=score&community_id=1`

---

### 投票

| 方法 | 路径 | 是否需要认证 | 说明 |
|---|---|---|---|
| POST | `/api/v1/vote` | 是 | 对帖子投票 |

**请求体**
```json
{
  "post_id": "666306532232663040",
  "direction": 1
}
```

| `direction` 值 | 含义 |
|---|---|
| `1` | 赞成票 |
| `-1` | 反对票 |
| `0` | 取消投票 |

> 帖子发布超过一年后将无法继续投票。

---

## 统一响应格式

```json
{
  "code": 1000,
  "msg":  "success",
  "data": {}
}
```

**常见错误码**

| 错误码 | 含义 |
|---|---|
| 1000 | 成功 |
| 1001 | 参数错误 |
| 1002 | 用户已存在 |
| 1003 | 用户名或密码错误 |
| 1004 | 用户不存在 |
| 1005 | 需要登录 |
| 1006 | 无效的 Token |
| 1007 | 服务器繁忙 |

---

## 投票算法说明

帖子创建时，Redis 中初始化两个有序集合：

- `bluebell:post:time` — 以创建时间戳为分数，用于按时间排序
- `bluebell:post:score` — 初始值等于创建时间戳，随投票更新

每次投票按如下规则更新 `post:score`：

| 操作 | 分数变化 |
|---|---|
| 首次赞成 | +432 |
| 反对改赞成 | +864（+432×2） |
| 首次反对 | -432 |
| 赞成改反对 | -864 |
| 取消投票 | ±432（恢复） |

社区内帖子排序使用 Redis `ZINTERSTORE` 将社区 Set 与全局 ZSet 取交集实现。
