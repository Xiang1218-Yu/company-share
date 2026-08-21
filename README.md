# 团队快捷指令共享平台（Team Command Share）

团队内部的命令行指令共享工具：成员可发布、搜索、复制执行常用命令，减少重复沟通。

> 本项目按 `system.md` 需求实现。后端使用 Go（Gin / GORM / SQLite / JWT / Zap / Viper），
> 前端使用原生 HTML + JavaScript（轻量 hash 路由 SPA），由 Go 服务静态资源。

## 技术栈

| 层级 | 选型 |
|------|------|
| 后端框架 | Gin |
| ORM | GORM |
| 数据库 | SQLite（默认）/ PostgreSQL |
| 认证 | JWT（golang-jwt/v5） |
| 日志 | Zap |
| 配置 | Viper（环境变量） |
| 前端 | 原生 HTML + 原生 JS（ES Module） |

## 目录结构

```
company-share/
├── main.go                     # 进程入口（生命周期）
├── go.mod
├── internal/
│   ├── config/                 # 配置加载与校验
│   ├── models/                 # GORM 模型（单一职责：数据结构）
│   ├── database/               # 连接、迁移、种子数据
│   ├── repositories/          # 数据访问层（每实体一文件）
│   ├── services/               # 业务编排层
│   ├── handlers/               # HTTP 处理层
│   ├── middleware/             # 认证 / 日志 / CORS / 静态资源
│   ├── server/                 # 路由装配与 HTTP 服务
│   ├── dto/                    # 请求/响应 DTO（与模型解耦）
│   └── utils/                  # 通用工具（JWT / 密码 / 分页 / 响应）
└── web/static/                 # 前端静态资源
    ├── index.html
    ├── css/app.css
    └── js/                     # api / router / util / components / pages
```

## 分层与单一职责

- **config**：仅读取与校验配置，不初始化组件。
- **models**：仅定义数据结构与表名，不含行为。
- **database**：仅负责连接、自动迁移、种子数据。
- **repositories**：仅负责单表的 CRUD，每个实体一个文件。
- **services**：编排业务流程（如发布指令 = 写指令 + 处理标签 + 写占位符 + 审计），不直接接触 `*gorm.DB` 的细节。
- **handlers**：仅做 HTTP 解析、调用 service、返回响应，不含业务规则。
- **middleware**：横切关注点（认证、鉴权、日志、CORS、静态资源）。
- **server**：路由注册与服务生命周期。
- **utils**：与业务无关的纯函数（JWT、密码哈希、分页、响应封装、模板渲染）。

## 快速开始

```bash
# 1. 构建并运行
export JWT_SECRET="your-secret-here"   # 必须设置
go build -o cmd-share ./main.go
./cmd-share

# 或直接运行
JWT_SECRET="your-secret-here" go run ./main.go
```

默认监听 `:8080`，打开 http://localhost:8080 即可使用。

### 默认管理员

首次启动会自动创建管理员账号（仅当用户表为空时）：

- 邮箱：`admin@team.local`
- 密码：`admin123`

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `SERVER_PORT` | 服务端口 | `8080` |
| `DB_TYPE` | 数据库类型 `sqlite`/`postgres` | `sqlite` |
| `DB_DSN` | 数据库连接串 | `./data.db` |
| `JWT_SECRET` | JWT 签名密钥 | **必须设置** |
| `JWT_EXPIRE_HOURS` | 令牌过期小时 | `24` |
| `LOG_LEVEL` | 日志级别 | `info` |
| `LOG_FORMAT` | 日志格式 `json`/`console` | `console` |

切换到 PostgreSQL：

```bash
export DB_TYPE=postgres
export DB_DSN="host=localhost user=share password=share dbname=cmdshare port=5432 sslmode=disable"
```

## API 一览

所有接口前缀 `/api/v1`，需登录的接口在请求头携带 `Authorization: Bearer <token>`。

| 方法 | 路径 | 说明 | 鉴权 |
|------|------|------|------|
| POST | /auth/register | 注册 | — |
| POST | /auth/login | 登录 | — |
| POST | /auth/logout | 登出 | ✓ |
| GET | /auth/me | 当前用户 | ✓ |
| PUT | /auth/me | 编辑资料 | ✓ |
| GET | /commands | 指令列表（q/category/tag/sort/page/page_size） | — |
| GET | /commands/hot | 热门 TOP10 | — |
| GET | /commands/:id | 指令详情 | — |
| POST | /commands | 创建指令 | ✓ |
| PUT | /commands/:id | 更新指令（作者/管理员） | ✓ |
| DELETE | /commands/:id | 删除指令（作者/管理员） | ✓ |
| POST | /commands/:id/use | 记录使用 | ✓ |
| POST | /commands/:id/favorite | 收藏/取消 | ✓ |
| GET | /favorites | 我的收藏 | ✓ |
| GET | /categories | 分类列表 | — |
| POST | /categories | 新建分类 | 管理员 |
| PUT | /categories/:id | 编辑分类 | 管理员 |
| DELETE | /categories/:id | 删除分类 | 管理员 |
| GET | /tags | 标签列表 | — |
| GET | /stats/dashboard | 数据看板 | — |
| GET | /stats/my | 个人统计 | ✓ |

### 创建指令示例

```json
POST /api/v1/commands
{
  "title": "查看 Pod 日志",
  "content": "kubectl logs {{pod_name}} -n {{namespace}} --tail=100",
  "description": "获取指定 Pod 的最近日志",
  "category_id": "<分类ID>",
  "is_public": true,
  "tags": ["k8s", "日志"],
  "placeholders": [
    { "key": "pod_name", "label": "Pod 名称", "type": "string" },
    { "key": "namespace", "label": "命名空间", "type": "select",
      "default_value": "default", "options": ["default", "prod"] }
  ]
}
```

## 功能覆盖

- ✅ 用户注册/登录/登出（JWT，24h 过期）
- ✅ 用户角色（admin/member）、个人资料编辑
- ✅ 指令发布/编辑/删除（仅作者或管理员）
- ✅ 关键词搜索、分类筛选、标签筛选、按热度/时间排序
- ✅ 一键复制、使用次数自动统计、最近使用列表
- ✅ 指令收藏
- ✅ 参数占位符（string/number/select），前端填写后渲染并复制
- ✅ 使用记录（成功/失败）、个人执行历史
- ✅ 分类管理（管理员）、标签自动统计
- ✅ 数据看板（总指令数、总使用次数、热门 TOP10、活跃分类 TOP5）
- ✅ 敏感命令风险提示（含 password/token/secret 等）
- ✅ 操作审计日志（发布/编辑/删除）
- ✅ 优雅关闭、请求日志、panic 恢复

## 开发说明

- 前端为纯静态 SPA，修改 `web/static/` 下文件后刷新即可生效（无需构建）。
- 数据库变更通过 GORM `AutoMigrate` 自动处理。
- 日志默认 console 彩色格式；生产可设 `LOG_FORMAT=json`。
