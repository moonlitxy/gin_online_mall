# Gin Online Mall

这是一个基于 Gin 框架开发的在线商城项目，旨在提供一个高并发、分布式、功能完善的电商平台。

## 功能列表

- **用户管理**
  - 用户注册、登录
  - 用户信息管理
- **商品管理**
  - 商品发布、编辑、删除
  - 商品分类管理
  - 商品库存管理
- **优惠券管理**
  - 优惠券创建、发放、使用
- **商品浏览足迹**
- **商品收藏记录**
- **购物车功能**
  - 商品添加、删除、数量修改
  - 购物车结算
- **订单管理**
  - 订单创建、查询、状态更新
- **扫码支付**
- **订单评论**
- **协同过滤**
- **秒杀活动**
- **数据统计**
- **商品推荐功能**
- **并发处理**
  - 并发加库存
  - 并发买商品
- **分布式支持**

## 项目结构

```
gin_online_mall/
├── api/                  # API 路由定义
├── config/               # 配置文件
│   └── config.yaml
├── internal/             # 内部业务逻辑
│   ├── controller/       # 控制器层
│   ├── middleware/       # 中间件
│   ├── model/            # 数据模型
│   ├── repository/       # 数据仓库层
│   └── service/          # 服务层
├── pkg/                  # 工具包
│   └── database/         # 数据库相关
│       └── mysql.go
├── main.go               # 项目入口文件
├── go.mod
├── go.sum
└── README.md
```

## 如何运行

### 1. 数据库配置

请在 `config/config.yaml` 文件中配置您的 MySQL 数据库连接信息：

```yaml
mysql:
  username: your_username
  password: your_password
  host: your_host
  port: your_port
  database: your_database_name
```

确保您的 MySQL 数据库已启动，并且 `gin_online_mall` 数据库已创建。

### 2. 运行项目

```bash
cd /d:/IT/GoPath/go/src/golang-study/gin_online_mall
go run main.go
```

项目将运行在 `http://localhost:8080` (或您在 `config.yaml` 中配置的端口)。

## 后续开发计划

- 实现用户认证（JWT）
- 实现商品管理 API
- 实现优惠券管理 API
- 实现购物车、订单等核心业务逻辑
- 引入消息队列（Kafka/RabbitMQ）实现异步处理和分布式事务
- 引入 Redis 实现缓存和分布式锁
- 实现秒杀系统
- 实现商品推荐和协同过滤算法
- 部署到 Docker/Kubernetes# gin_online_mall
