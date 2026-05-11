# Neogo API

基于 **Go + Gin + GORM + MySQL** 构建的后端 API 服务，包含用户注册、登录、JWT 认证模块。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.26 |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL |
| 认证 | JWT (HS256) |
| 密码加密 | bcrypt |

## 项目结构

```
neogo/
├── main.go              # 入口文件，路由配置
├── config/
│   └── config.go        # 数据库配置 & .env 加载
├── models/
│   └── user.go          # 用户模型 & 请求/响应结构体
├── handlers/
│   └── auth.go          # 注册、登录、获取资料处理器
├── middleware/
│   └── auth.go          # JWT 认证中间件
├── utils/
│   ├── jwt.go           # JWT 生成 & 解析
│   └── password.go      # bcrypt 密码加密 & 校验
├── .env                 # 环境变量配置
├── .env.example         # 环境变量模板
├── go.mod / go.sum
└── neogo                # 编译后的可执行文件
```

## 快速开始

### 前置条件

- Go 1.21+
- MySQL 5.7+ / 8.0

### 1. 配置数据库

修改 `.env` 文件中的数据库连接信息：

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=neogo
JWT_SECRET=your-jwt-secret-key
```

### 2. 创建数据库

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS neogo DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

### 3. 启动服务

```bash
go run main.go
```

或编译后运行：

```bash
go build -o neogo .
./neogo
```

服务默认启动在 **http://localhost:8080**

## API 文档

### 欢迎页

```
GET /
```

返回 API 信息和可用端点列表。

### 用户注册

```
POST /api/register
Content-Type: application/json

{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
}
```

**成功响应 (201):**

```json
{
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### 用户登录

```
POST /api/login
Content-Type: application/json

{
    "username": "testuser",
    "password": "123456"
}
```

**成功响应 (200):**

```json
{
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### 获取用户资料

```
GET /api/profile
Authorization: Bearer <token>
```

**成功响应 (200):**

```json
{
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2026-05-11T22:59:05.855+08:00"
}
```

## 错误码

| HTTP 状态码 | 说明 |
|-------------|------|
| 201 | 创建成功 |
| 200 | 请求成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 / Token 无效 |
| 404 | 资源不存在 |
| 409 | 资源冲突（如用户名已存在） |
| 500 | 服务器内部错误 |

## 测试

```bash
# 注册
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456"}'

# 登录
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"123456"}'

# 获取资料（替换 <token> 为实际 token）
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer <token>"
```
