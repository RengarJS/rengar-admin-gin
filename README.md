# Rengar Admin Gin 后台管理系统

基于 **Go + Gin + GORM + go-redis** 构建的现代化 RBAC 后台管理系统后端，与 `rengar-admin-fastapi` 保持 **1:1 接口契约、表结构、JWT/Redis 约定与业务规则一致**，可直接对接同一份 MySQL、Redis 与 Rengar Admin 前端。

## 技术栈

- **Web 框架**: Gin (`github.com/gin-gonic/gin`)
- **ORM**: GORM (`gorm.io/gorm` + `gorm.io/driver/mysql`)
- **缓存与会话**: go-redis v9 (`github.com/redis/go-redis/v9`)
- **配置管理**: Viper（`configs/` 多环境 YAML + 私有覆盖 + 进程环境变量覆盖）
- **认证与安全**: `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt`

## 目录结构

```text
rengari-admin-gin/
├── cmd/
│   ├── server/main.go          # HTTP 服务入口（支持优雅退出）
│   └── init/main.go            # 初始化命令行工具（sync_data / sync_api / sync_user）
├── configs/
│   ├── config.yaml                  # 基础默认配置
│   ├── config.dev.yaml              # 开发环境配置（127.0.0.1:8000, debug）
│   ├── config.test.yaml             # 测试环境配置（0.0.0.0:8000, test）
│   ├── config.prod.yaml             # 生产环境配置（0.0.0.0:8000, release）
│   ├── config.local.yaml.example    # 本地开发私有配置模板（复制为 config.local.yaml 使用）
│   └── config.prod.local.yaml.example # 生产环境私有配置模板（部署到 config.prod.local.yaml）
├── internal/
│   ├── config/                 # 配置加载与环境变量覆盖
│   ├── constant/               # Status / MenuType 枚举（API 整数 <-> MySQL ENUM 双向映射）
│   ├── database/               # MySQL (GORM) 与 Redis 客户端
│   ├── dto/                    # 请求/响应 DTO
│   ├── handler/                # Gin HTTP Handler 层
│   ├── initcmd/                # sync_data / sync_api / sync_user 实现
│   ├── middleware/             # CORS、Recovery、JWT 认证、RBAC 默认拒绝鉴权
│   ├── model/                  # GORM 表模型
│   ├── pkg/                    # 响应、JWT、密码、分页、双命名绑定、滑块拼图验证码生成
│   ├── router/                 # 路由注册与受控接口元数据表
│   └── service/                # 业务逻辑层
├── sql/rengar_admin.sql        # 初始化表结构与基础数据脚本
└── Makefile                    # 常用开发/初始化/构建命令
```

## 环境配置说明（Gin 习惯）

配置加载优先级（由低到高）：

1. `configs/config.yaml`
2. `configs/config.<APP_ENV>.yaml`（`APP_ENV` 支持 `dev` / `test` / `prod`，默认 `dev`；同时兼容 FastAPI 的小写 `env`）
3. `configs/config.<APP_ENV>.local.yaml`（各环境私有敏感配置，已被 Git 忽略）
4. `configs/config.local.yaml`（仅 `dev` 环境自动加载，已被 Git 忽略）
5. 进程环境变量（最高优先级，仅用于运行期覆盖，不加载 `.env` 文件）

常用环境变量：

| 变量 | 说明 | 兼容旧变量 |
| --- | --- | --- |
| `APP_ENV` | 运行环境（`dev` / `test` / `prod`，默认 `dev`） | `env` |
| `GIN_MODE` | Gin 模式（`debug` / `test` / `release`，默认按 `APP_ENV` 映射） | - |
| `SERVER_HOST` | 监听地址 | `API_HOST` |
| `SERVER_PORT` | 监听端口（默认 `8000`） | `API_PORT` |
| `DB_HOST` / `DB_PORT` / `DB_USERNAME` / `DB_PASSWORD` / `DB_DATABASE` | MySQL 连接配置 | 同名 |
| `DB_POOL_SIZE` / `DB_MAX_IDLE_CONNS` / `DB_ECHO` | 数据库连接池与 SQL 日志 | 同名 |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_DB` / `REDIS_PASSWORD` | Redis 连接配置 | 同名 |
| `JWT_SECRET` / `JWT_ALGORITHM` / `JWT_EXPIRE_MINUTES` | JWT 密钥、算法与过期分钟 | `TOKEN_SECRET_KEY` / `TOKEN_ALGORITHM` / `TOKEN_EXPIRE_MINUTES` |

## 快速启动

```bash
# 1. 复制本地敏感配置并填写 MySQL / Redis 密码与 JWT 密钥
cp configs/config.local.yaml.example configs/config.local.yaml

# 2. 启动开发服务（默认 http://127.0.0.1:8000）
make dev
# 或直接运行：
go run ./cmd/server
```

## 初始化命令

```bash
# 增量同步受控接口到 apis 表（安全幂等，保留已有 ID 和启停状态）
make sync-api

# 幂等创建默认超级管理员角色与账号（admin / admin@2027）
make sync-user

# 执行 sql/rengar_admin.sql 重建表并导入初始数据（破坏性，仅限空库或确认覆盖时执行）
make sync-data
```

## 生产部署

在项目根目录执行 `./deploy/deploy.sh root@服务器地址 22 1.0.0`，最后一个参数是 Docker 镜像标签。使用 Go、Docker Buildx 和 SSH，服务器需有 Docker、Bash、flock、curl 和 Python 3。脚本运行默认测试，交叉编译 Linux amd64 服务，上传镜像，不执行初始化或数据库迁移。

目标服务器使用 shared-services 网络中的 mysql8 和 redis。首次部署前参考 `configs/config.prod.local.yaml.example` 在服务器配置 `/opt/rengar-admin-gin/configs/config.prod.local.yaml`（注意容器以非 root 用户 `65532` 运行，需保证容器可读该挂载文件）。部署时仅以只读方式挂载此文件，不覆盖服务器配置，不要提交密码或 JWT 密钥。

脚本先在临时回环端口验证验证码接口，再替换监听 `127.0.0.1:8000` 的 rengar-admin-python 或 rengar-admin-gin。切换期间可能短暂中断。本机或公网验证码检查失败时自动恢复原容器。首次成功切换后保留已停止的 FastAPI 容器。需要退回 FastAPI 时，在服务器执行 `docker stop rengar-admin-gin && docker start rengar-admin-python`。再次部署前先将已停止的 Gin 容器改名，避免占用服务名。
