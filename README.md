# PlanFlow 工作台

> 个人/团队工作任务管理平台，支持期望清单、执行任务、日历安排、自动日报、项目工时统计与 RBAC 权限管理。

---

## 一、系统简介

**PlanFlow 工作台** 是一套面向工作流管理的全栈应用，帮助用户从「想做的事」到「正在做的事」再到「已完成的事」形成闭环，并通过 AI（Ollama）自动生成日报与总结，通过邮件进行提醒与汇报。

### 1.1 核心功能

| 模块 | 说明 |
|------|------|
| **期望清单** | 罗列想做的事项，支持任务拆分；可拉取到执行任务进行安排 |
| **执行任务** | 支持手动创建或从期望清单拉取；日历视图展示每日任务，延期任务醒目标记 |
| **延期复盘** | 点击延期任务可填写复盘原因（Markdown），选择放回期望池或放弃 |
| **已完成** | 任务完成后归档，支持按日查看、AI 总结 |
| **工作日报** | 系统预设 5 套模板，根据完成任务自动生成，无需人工填写 |
| **项目工时** | 期望清单可选填项目名，管理员可查看按项目、按人员的工时统计 |
| **提醒与通知** | 每日任务提醒、定期状态更新提醒、日报邮件发送 |
| **RBAC 权限** | 用户/角色/权限/菜单/部门管理，数据范围（全部/部门/本人） |

### 1.2 技术栈

| 层级 | 技术 | 说明 |
|------|------|------|
| 前端 | Vue 3 + Vite | 基于 `web/` 模板，FullCalendar 日历，Markdown 编辑器 |
| 后端 | Go + Iris + GORM | 遵循 `specification/Golang.md` 企业级规范 |
| 异步任务 | Rust | 邮件、Ollama 调用、日报生成，遵循 `specification/Rust.md` |
| 数据库 | MySQL 8.0 | 端口 3307，数据库名 `workbench` |
| AI | Ollama | 宿主机运行，Worker 通过 `host.docker.internal:11434` 调用 |
| 部署 | Docker Compose | 一键启动 |

---

## 二、系统架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Docker Compose 编排                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐    ┌───────────┐  │
│  │  Vue3 Web    │───▶│  Go Backend  │◀──▶│   MySQL     │    │  Rust     │  │
│  │  (5173)      │    │  (8080)      │    │  (3307)     │    │  Worker   │  │
│  └──────────────┘    └──────┬───────┘    └──────────────┘    └─────┬─────┘  │
│         │                   │                                         │      │
└─────────┼───────────────────┼────────────────────────────────────────┼──────┘
          │                   │                                         │
          │                   │              ┌──────────────────────────┘
          │                   │              │
          │                   │              ▼
          │                   │    ┌─────────────────┐     ┌─────────────────┐
          │                   │    │ Ollama (宿主机)  │     │  SMTP 邮件服务   │
          │                   │    │ :11434          │     │  (系统设置配置)  │
          │                   │    └─────────────────┘     └─────────────────┘
```

- **Web**：Vite 代理 `/api` 到 Backend
- **Backend**：提供 REST API，GORM 操作 MySQL
- **Worker**：轮询 `job_queue`，执行发邮件、调 Ollama、生成日报

---

## 三、目录结构

```
工作台/
├── README.md                 # 本文件
├── docker-compose.yml        # 编排：mysql + backend + web + worker
├── .cursorrules              # 版本管理规范
│
├── backend/                  # Go Iris API
│   ├── main.go
│   ├── go.mod / go.sum
│   ├── config/
│   ├── pkg/                  # response, errors, validator, logger, utils
│   ├── internal/             # middleware, registry
│   ├── modules/
│   │   ├── expectation/      # 期望清单
│   │   ├── task/             # 执行任务
│   │   ├── completed/        # 已完成
│   │   ├── job/              # Worker 任务队列
│   │   ├── user/             # RBAC 用户
│   │   ├── role/             # RBAC 角色
│   │   ├── permission/       # RBAC 权限
│   │   ├── menu/             # RBAC 菜单
│   │   ├── department/       # RBAC 部门
│   │   ├── system_config/    # 系统配置（加密存储）
│   │   └── report/           # 项目工时统计
│   ├── tests/
│   └── Dockerfile
│
├── web/                      # Vue 3 前端
│   ├── src/
│   │   ├── views/            # 页面组件
│   │   ├── api/              # API 封装
│   │   ├── router/
│   │   └── utils/
│   ├── package.json
│   └── Dockerfile
│
├── worker/                   # Rust 异步任务
│   ├── Cargo.toml
│   ├── src/
│   │   ├── main.rs
│   │   ├── config/
│   │   ├── ollama.rs
│   │   ├── email.rs
│   │   └── jobs/
│   ├── tests/
│   └── Dockerfile
│
├── docs/
│   ├── RELEASES.md           # Release 版本记录
│   ├── TEST_CHECKLIST.md     # 完整测试清单
│   └── TEST_REPORT_*.md      # 测试报告
│
├── scripts/
│   ├── init_db.sql
│   ├── seed_rbac.sql         # RBAC 默认 admin 与权限
│   └── test_api.sh
│
└── specification/
    ├── Golang.md             # 后端开发规范
    └── Rust.md               # Worker 开发规范
```

---

## 四、快速启动

### 4.1 前置条件

- Docker、Docker Compose
- 宿主机运行 Ollama：`ollama serve`（端口 11434）
- （可选）SMTP 账号，用于邮件功能

### 4.2 启动

```bash
docker-compose up -d
```

- Web: http://localhost:5173
- Backend API: http://localhost:8080
- 健康检查: http://localhost:8080/health

### 4.3 首次登录

- 默认账号：`admin` 或 `admin@workbench.local`（任选其一）
- 初始密码：`Admin123`
- 登录后需在「系统设置」中配置：加密密钥、邮件 SMTP（若使用邮件功能）

---

## 五、数据库设计

### 5.1 RBAC 表

| 表名 | 说明 | 关键字段 |
|------|------|----------|
| users | 用户 | name, email, password_enc, dept_id, status(1启用0禁用) |
| departments | 部门 | parent_id, name |
| roles | 角色 | code, name |
| menus | 菜单 | parent_id, path, name, icon |
| permissions | 权限 | menu_id, code(如 expectation:view), action |
| user_roles | 用户-角色 | user_id, role_id |
| role_permissions | 角色-权限 | role_id, permission_id |
| role_data_scopes | 数据范围 | role_id, scope_type(all/dept/self) |
| operation_logs | 操作审计 | user_id, action, resource, created_at |

### 5.2 业务表

| 表名 | 说明 | 关键字段 |
|------|------|----------|
| expectations | 期望清单 | title, description, project_name(非必填), user_id |
| expectation_tasks | 期望子任务 | expectation_id, title, sort |
| tasks | 执行任务 | title, plan_start_at, plan_end_at, project_name, status, user_id |
| task_overdue_logs | 延期复盘 | task_id, reason_md, action(put_back/abandon) |
| completed_tasks | 已完成 | 继承 task，增加 completed_at |
| job_queue | Worker 任务 | type, payload, status |
| system_config | 系统配置 | key, value(敏感项 AES 加密) |
| daily_report_templates | 日报模板 | name, content_template |
| daily_reports | 日报记录 | user_id, date, content |

### 5.3 权限码与模块

| 权限码 | 模块 |
|--------|------|
| expectation:view/create/edit/delete | 期望清单 |
| task:view/create/edit/delete | 执行任务 |
| completed:view | 已完成 |
| user:view/create/edit/delete | 用户管理 |
| role:view/create/edit/delete | 角色管理 |
| permission:view/edit | 权限管理 |
| menu:view/edit | 菜单管理 |
| department:view/edit | 部门管理 |
| system:settings | 系统设置 |
| report:project_hours | 项目工时统计 |

---

## 六、API 设计

### 6.1 基础路径

- 前缀：`/api/v1`
- 认证：`Authorization: Bearer <token>`
- 响应格式：`{ code, message, data, timestamp }`

### 6.2 主要接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /auth/login | 登录 |
| GET | /auth/permissions | 当前用户权限 |
| GET | /auth/menus | 当前用户菜单 |
| CRUD | /expectations | 期望清单 |
| CRUD | /tasks | 执行任务 |
| POST | /tasks/:id/overdue-retrospect | 延期复盘 |
| GET | /completed | 已完成 |
| CRUD | /users | 用户管理 |
| POST | /users/:id/disable | 禁用用户 |
| CRUD | /roles | 角色管理 |
| GET | /report/project-hours | 项目工时统计 |
| GET/PUT | /system-config | 系统配置 |

详细接口见 Backend 代码与 `docs/`。

---

## 七、Worker 任务类型

| 类型 | 说明 | 触发 |
|------|------|------|
| daily_reminder | 今日任务邮件提醒 | 每日早晨定时 |
| status_reminder | 任务状态更新提醒 | 定期 |
| daily_summary | 当日完成 AI 总结，邮件发送 | 每日晚间 |
| daily_report | 根据完成的任务 + 模板生成日报 | 每日 |

Worker 从 Backend 拉取 `job_queue` 执行，SMTP 配置通过 Backend API 获取（解密后）。

---

## 八、开发规范

### 8.1 版本管理

遵循 `.cursorrules`：语义化版本（X.Y.Z），任务拆分、迭代流程、Release 记录格式。

### 8.2 完成标准

- **编译通过**：Backend `go build`、Worker `cargo build`、Web `npm run build` 均需通过
- **测试**：新增功能需有对应测试用例

### 8.3 日志

- Backend：保留完整请求/响应日志，便于测试验证
- 测试通过标准：后端日志与预期一致

### 8.4 安全

- 用户密码、SMTP 密码等：AES-256-GCM 对称加密存储
- 加密密钥：系统设置中配置，不依赖环境变量（首启时需在系统设置中初始化）

---

## 九、迭代实施顺序

1. **Phase 1 - 基础**：MySQL、Go 骨架、docker-compose
2. **Phase 2 - RBAC**：用户/角色/权限/菜单/部门、中间件、系统管理页面
3. **Phase 3 - 业务**：期望、任务、已完成 API，与 RBAC 融合
4. **Phase 4 - 前端**：工作台页面、路由守卫、v-permission
5. **Phase 5 - Worker**：邮件、Ollama、日报
6. **Phase 6 - 测试**：完整测试清单、自动化测试、报告
7. **Phase 7 - 打磨**：FullCalendar、延期复盘、日报模板、项目工时

---

## 十、接续开发指引

### 10.1 快速定位

- **后端业务逻辑**：`backend/modules/<模块名>/`
- **前端页面**：`web/src/views/`
- **API 封装**：`web/src/api/`
- **Worker 任务**：`worker/src/jobs/`
- **规范参考**：`specification/Golang.md`、`specification/Rust.md`

### 10.2 添加新模块（后端）

1. 在 `backend/modules/` 下新建目录，实现 model、dto、repository、service、controller、module
2. 在 `main.go` 中注册模块
3. 在 `scripts/seed_rbac.sql` 中补充权限点与菜单（若有）

### 10.3 添加新页面（前端）

1. 在 `web/src/views/` 新建 Vue 组件
2. 在 `web/src/router/index.js` 添加路由，设置 `meta.permission`
3. 在 `web/src/api/` 添加对应 API 封装
4. 在 MainLayout 侧边栏增加菜单项（或由权限菜单接口动态下发）

### 10.4 添加 Worker 任务

1. 在 `worker/src/jobs/` 实现任务逻辑
2. Backend 在适当时机写入 `job_queue`
3. Worker 轮询并执行，更新任务状态

### 10.5 测试

- 运行 `docs/TEST_CHECKLIST.md` 中用例
- 输出 `docs/TEST_REPORT_YYYYMMDD.md`
- 检查 Backend 日志与预期一致

---

## 十一、常见问题

**Q: 邮件发不出去？**  
A: 检查系统设置中的 SMTP 配置，确认加密密钥已配置。

**Q: Ollama 调用失败？**  
A: 确保宿主机运行 `ollama serve`，Worker 通过 `host.docker.internal:11434` 访问；Linux 下需在 docker-compose 中配置 `extra_hosts: host.docker.internal:host-gateway`。

**Q: 默认管理员密码在哪？**  
A: 首次启动后查看 `docker-compose logs backend`，会输出随机生成的密码。

**Q: 数据库损坏如何重置？**  
A: `docker-compose down -v && docker-compose up -d`，会清空卷并重新初始化（数据丢失）。

---

## 十二、许可证与贡献

- 本项目为工作台内部使用
- 贡献与迭代请遵循 `.cursorrules` 中的版本管理规范
