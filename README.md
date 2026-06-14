# Hermes Web Backend

一个本地的Hermes Web后台系统，基于Codex Agent Loop调度机制，支持多agent协同工作。

## 特性

- 多Agent协同工作
- 基于Codex Agent Loop的调度机制
- 游戏化动画展示
- 支持多家大模型服务
- 实时监控和日志
- 跨平台桌面应用

## 快速开始

### 安装

#### Windows
```powershell
.\install.ps1
```

#### Linux/macOS
```bash
chmod +x install.sh
./install.sh
```

### 启动

```bash
# Windows
.\hermes.exe

# Linux/macOS
./hermes
```

访问 http://localhost:8080

## 技术栈

- **后端**: Go, Google ADK
- **前端**: React, Vite 8
- **桌面**: Wails
- **数据库**: SQLite
- **动画**: WebGPU
- **通信**: WebSocket

## 架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Wails Desktop App                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Left      │  │   Center    │  │   Right     │         │
│  │  Projects   │  │  Chat/Conv  │  │  Animation  │         │
│  │   Panel     │  │   Panel     │  │   Panel     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Go Backend (ADK)                         │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Agent     │  │   Task      │  │   Model     │         │
│  │  Manager    │  │  Scheduler  │  │  Gateway    │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

## API文档

### 项目API
- `GET /api/projects` - 获取项目列表
- `POST /api/projects` - 创建项目
- `GET /api/projects/:id` - 获取项目详情
- `PUT /api/projects/:id` - 更新项目
- `DELETE /api/projects/:id` - 删除项目

### Agent API
- `GET /api/agents` - 获取agent列表
- `POST /api/agents` - 创建agent
- `GET /api/agents/:id` - 获取agent详情
- `PUT /api/agents/:id` - 更新agent状态
- `DELETE /api/agents/:id` - 删除agent

### 任务API
- `GET /api/tasks` - 获取任务列表
- `POST /api/tasks` - 创建任务
- `GET /api/tasks/:id` - 获取任务详情
- `PUT /api/tasks/:id` - 更新任务状态
- `DELETE /api/tasks/:id` - 删除任务

### 模型API
- `GET /api/models` - 获取模型列表
- `POST /api/models` - 创建模型
- `GET /api/models/:id` - 获取模型详情
- `PUT /api/models/:id` - 更新模型
- `DELETE /api/models/:id` - 删除模型

### WebSocket
- `ws://localhost:8080/ws/agent/:id` - Agent实时状态
- `ws://localhost:8080/ws/task/:id` - 任务进度推送
- `ws://localhost:8080/ws/animation` - 动画数据流

### 运行模式

| 模式 | 说明 |
|------|------|
| `yolo` | 自动执行，无需确认（默认） |
| `plan` | 执行前需确认计划 |

## 许可证

MIT License
