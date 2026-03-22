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
├── scripts/
│   ├── init_db.sql
│   ├── seed_rbac.sql         # RBAC 默认 admin 与权限
│   └── test_api.sh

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

## 五、常见问题

**Q: 邮件发不出去？**  
A: 检查系统设置中的 SMTP 配置，确认加密密钥已配置。

**Q: Ollama 调用失败？**  
A: 确保宿主机运行 `ollama serve`，Worker 通过 `host.docker.internal:11434` 访问；Linux 下需在 docker-compose 中配置 `extra_hosts: host.docker.internal:host-gateway`。

**Q: 默认管理员密码在哪？**  
A: 首次启动后查看 `docker-compose logs backend`，会输出随机生成的密码。

**Q: 数据库损坏如何重置？**  
A: `docker-compose down -v && docker-compose up -d`，会清空卷并重新初始化（数据丢失）。

