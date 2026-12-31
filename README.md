# Rengar Admin Gin 后台管理系统

基于 **Go + Gin + GORM + go-redis** 构建的现代化 RBAC 后台管理系统后端，与 `rengar-admin-fastapi` 保持 **1:1 接口契约、表结构、JWT/Redis 约定与业务规则一致**，可直接对接同一份 MySQL、Redis 与 Rengar Admin 前端。

## 技术栈

- **Web 框架**: Gin (`github.com/gin-gonic/gin`)
- **ORM**: GORM (`gorm.io/gorm` + `gorm.io/driver/mysql`)
- **缓存与会话**: go-redis v9 (`github.com/redis/go-redis/v9`)
- **配置管理**: Viper（`configs/` 单环境单 YAML 文件，无多层叠加）
- **认证与安全**: `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt`

## 目录结构

```text
rengari-admin-gin/
├── cmd/
│   ├── server/main.go          # HTTP 服务入口（支持优雅退出）
│   └── init/main.go            # 初始化命令行工具（sync_data / sync_api / sync_user）
├── configs/
│   └── config.example.yaml     # 唯一入库的完整配置模板（按环境复制使用）
├── internal/
│   ├── config/                 # 单文件 YAML 配置加载与校验
│   ├── constant/               # Status / MenuType 枚举（API 整数 <-> MySQL ENUM 双向映射）
│   ├── database/               # MySQL (GORM) 与 Redis 客户端
│   ├── dto/                    # 请求/响应 DTO
│   ├── handler/                # Gin HTTP Handler 层
│   ├── initcmd/                # sync_data / sync_api / sync_user 实现
│   ├── middleware/             # CORS、Recovery、JWT 认证、RBAC 默认拒绝鉴权
│   ├── model/                  # GORM 表模型
│   ├── pkg/                    # 响应、JWT、密码、RSA 加解密、分页、双命名绑定、滑块验证码
│   ├── router/                 # 路由注册与受控接口元数据表
│   └── service/                # 业务逻辑层
├── sql/rengar_admin.sql        # 初始化表结构与基础数据脚本
└── Makefile                    # 常用开发/初始化/构建命令
```

## 环境配置说明

每个环境对应一份完整、独立的 YAML 文件，不做多层叠加，也不读取 `.env`：

- `APP_ENV=dev`（默认）：加载 `configs/config.dev.yaml`
- `APP_ENV=test`：加载 `configs/config.test.yaml`
- `APP_ENV=prod`：加载 `configs/config.prod.yaml`
- 如需自定义路径，可通过 `CONFIG_FILE=/path/to/config.yaml` 直接指定。

Git 仅跟踪模板文件 `configs/config.example.yaml`，所有实际环境配置文件（`configs/config.*.yaml`）均已被 `.gitignore` 忽略，切勿提交真实凭据。

## 快速启动

```bash
# 1. 复制模板生成开发环境配置，并填写 MySQL / Redis 密码与 JWT 密钥
cp configs/config.example.yaml configs/config.dev.yaml

# 2. 启动开发服务（默认读取 configs/config.dev.yaml）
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

在项目根目录支持以下两种部署方式（使用 Go、Docker Buildx 和 SSH，服务器需有 Docker、Bash、flock、curl 和 Python 3。镜像内不包含任何配置文件，完全环境无关）：

1. **读取本机 `deploy` 配置（推荐）**：在被 `.gitignore` 忽略的 `configs/config.prod.yaml`（或通过 `CONFIG_FILE` / `-config` 指定的文件）中填写模板里的 `deploy` 段（`ssh_host`、`ssh_user`、`ssh_port`、`ssh_password`、`image_tag`；若使用 SSH 密钥登录可留空 `ssh_password`），然后执行：
   ```bash
   make deploy
   # 或：./deploy/deploy.sh
   # 或指定配置文件：go run ./cmd/deploy -config configs/config.local.yaml
   ```
   部署命令会通过临时 `SSH_ASKPASS` 文件安全传递 `ssh_password`（执行完毕自动清理），不会将密码暴露在命令行参数中。

2. **直接传参**：`./deploy/deploy.sh root@服务器地址 22 1.0.0`，最后一个参数是 Docker 镜像标签。

目标服务器使用 `shared-services` 网络中的 `mysql8` 和 `redis`。首次部署前参考 `configs/config.example.yaml` 在服务器创建 `/opt/rengar-admin-gin/configs/config.prod.yaml`（设置 `server.host: "0.0.0.0"`、`server.mode: "release"`、`database.host: "mysql8"`、`redis.host: "redis"` 以及真实密码和 JWT 密钥）。由于容器以非 root 用户 `65532` 运行，请确保宿主机该文件对容器可读（例如属主 `root:65532`、权限 `0640`）。部署脚本仅以只读方式挂载此文件到 `/app/configs/config.prod.yaml`，不上传或覆盖服务器配置。

脚本先在临时回环端口验证验证码接口，再替换监听 `127.0.0.1:8000` 的 `rengar-admin-python` 或 `rengar-admin-gin`。切换期间可能短暂中断。本机或公网验证码检查失败时自动恢复原容器。首次成功切换后保留已停止的 FastAPI 容器。需要退回 FastAPI 时，在服务器执行 `docker stop rengar-admin-gin && docker start rengar-admin-python`。再次部署前先将已停止的 Gin 容器改名，避免占用服务名。
