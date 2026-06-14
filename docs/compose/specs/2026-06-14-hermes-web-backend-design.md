# [S1] Hermes Web Backend Design

## [S2] Problem Statement

需要创建一个本地的Hermes Web后台系统，类似于Codex，但使用远程大模型作为leader来调度不同的agent进行协同协作。系统需要提供游戏化动画来展示agent之间的leader-worker协同关系。

## [S3] Solution Overview

基于Google ADK (Agent Development Kit) 构建Go后端，采用Codex的Agent Loop调度机制（观察-思考-行动-反馈循环），前端使用React + Vite 8，桌面应用使用Wails，数据库使用SQLite，动画使用WebGPU。

## [S4] Architecture Design

### [S4.1] 系统架构图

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
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Actor     │  │   Memory    │  │   Tool      │         │
│  │  System     │  │  System     │  │  System     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    SQLite Database                          │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Projects  │  │   Tasks     │  │   Agents    │         │
│  │   Table     │  │   Table     │  │   Table     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Messages  │  │   Models    │  │   Logs      │         │
│  │   Table     │  │   Table     │  │   Table     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

### [S4.2] 核心组件

#### [S4.2.1] Agent Manager
- 管理agent的生命周期（创建、销毁、重启）
- 自动根据负载管理agent数量
- 维护agent状态（忙碌、空闲、错误）

#### [S4.2.2] Task Scheduler
- 基于Codex Agent Loop的调度机制
- 实现"观察-思考-行动-反馈"循环
- 支持任务分解和依赖管理

#### [S4.2.3] Model Gateway
- 统一接口接入多家大模型服务
- 支持OpenAI、Claude、mimo、kimi、glm、minimax等
- 负载均衡和故障转移

#### [S4.2.4] Actor System
- 实现Actor模式通信
- 消息传递和状态管理
- 并发控制和隔离

## [S5] Codex Agent Loop Implementation

### [S5.1] Agent Loop 流程

```
┌─────────────────────────────────────────────────────────────┐
│                    Agent Loop                               │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐                                            │
│  │  Observe    │  观察环境状态、用户输入、任务状态           │
│  └──────┬──────┘                                            │
│         │                                                   │
│         ▼                                                   │
│  ┌─────────────┐                                            │
│  │   Think     │  分析当前状态，制定下一步计划               │
│  └──────┬──────┘                                            │
│         │                                                   │
│         ▼                                                   │
│  ┌─────────────┐                                            │
│  │    Act      │  执行具体动作（调用工具、生成代码等）       │
│  └──────┬──────┘                                            │
│         │                                                   │
│         ▼                                                   │
│  ┌─────────────┐                                            │
│  │  Feedback   │  收集执行结果，更新状态                    │
│  └──────┬──────┘                                            │
│         │                                                   │
│         └───────────────────────────────────────────────┐   │
│                                                         │   │
│                                                         ▼   │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │  Complete   │  │   Error     │  │   Retry     │         │
│  │   Task      │  │  Handling   │  │   Logic     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

### [S5.2] 调度策略

1. **任务分解**：将复杂任务分解为多个子任务
2. **依赖管理**：识别任务之间的依赖关系
3. **并行执行**：独立任务可以并行执行
4. **优先级调度**：支持任务优先级设置
5. **负载均衡**：自动分配任务给空闲agent

## [S6] Frontend Design

### [S6.1] 界面布局

```
┌─────────────────────────────────────────────────────────────┐
│                    Header Bar                               │
├──────────────┬──────────────────────┬───────────────────────┤
│              │                      │                       │
│   Projects   │    Chat/Conversation │   Animation/Review    │
│    Panel     │        Panel         │      Panel            │
│              │                      │                       │
│  ┌────────┐  │  ┌────────────────┐  │  ┌─────────────────┐  │
│  │Project1│  │  │                │  │  │                 │  │
│  │Project2│  │  │   Messages     │  │  │   2D Animation  │  │
│  │Project3│  │  │   History      │  │  │   Agent Status  │  │
│  │   ...  │  │  │                │  │  │   Task Flow     │  │
│  └────────┘  │  └────────────────┘  │  └─────────────────┘  │
│              │                      │                       │
│              │  ┌────────────────┐  │  ┌─────────────────┐  │
│              │  │   Input Box    │  │  │   Review Panel  │  │
│              │  │                │  │  │   (Switchable)  │  │
│              │  └────────────────┘  │  └─────────────────┘  │
│              │                      │                       │
└──────────────┴──────────────────────┴───────────────────────┘
```

### [S6.2] 动画设计

使用WebGPU实现2D小人动画，展示：
1. **Agent状态变化**：忙碌、空闲、错误等状态的可视化
2. **任务执行过程**：任务在agent之间的传递和执行
3. **数据流动**：数据在agent之间的流动
4. **Leader-Worker协同**：leader agent调度worker agents的可视化

## [S7] Database Schema

### [S7.1] 核心表结构

```sql
-- 项目表
CREATE TABLE projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Agent表
CREATE TABLE agents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT NOT NULL, -- 'leader' or 'worker'
    status TEXT DEFAULT 'idle', -- 'idle', 'busy', 'error'
    model_id INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (model_id) REFERENCES models(id)
);

-- 任务表
CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL,
    parent_task_id INTEGER,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed'
    priority INTEGER DEFAULT 0,
    assigned_agent_id INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES projects(id),
    FOREIGN KEY (parent_task_id) REFERENCES tasks(id),
    FOREIGN KEY (assigned_agent_id) REFERENCES agents(id)
);

-- 消息表
CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL,
    agent_id INTEGER,
    role TEXT NOT NULL, -- 'user', 'assistant', 'system'
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (task_id) REFERENCES tasks(id),
    FOREIGN KEY (agent_id) REFERENCES agents(id)
);

-- 模型配置表
CREATE TABLE models (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    provider TEXT NOT NULL, -- 'openai', 'claude', 'mimo', etc.
    api_key TEXT,
    endpoint TEXT,
    config JSON,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 日志表
CREATE TABLE logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    level TEXT NOT NULL, -- 'info', 'warn', 'error'
    source TEXT NOT NULL, -- 'agent', 'task', 'system'
    message TEXT NOT NULL,
    details JSON,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## [S8] API Design

### [S8.1] RESTful API

#### Projects API
- `GET /api/projects` - 获取项目列表
- `POST /api/projects` - 创建项目
- `GET /api/projects/:id` - 获取项目详情
- `PUT /api/projects/:id` - 更新项目
- `DELETE /api/projects/:id` - 删除项目

#### Agents API
- `GET /api/agents` - 获取agent列表
- `POST /api/agents` - 创建agent
- `GET /api/agents/:id` - 获取agent详情
- `PUT /api/agents/:id` - 更新agent状态
- `DELETE /api/agents/:id` - 删除agent

#### Tasks API
- `GET /api/tasks` - 获取任务列表
- `POST /api/tasks` - 创建任务
- `GET /api/tasks/:id` - 获取任务详情
- `PUT /api/tasks/:id` - 更新任务状态
- `DELETE /api/tasks/:id` - 删除任务

#### Messages API
- `GET /api/tasks/:id/messages` - 获取任务消息
- `POST /api/tasks/:id/messages` - 发送消息

#### Models API
- `GET /api/models` - 获取模型配置
- `POST /api/models` - 添加模型配置
- `PUT /api/models/:id` - 更新模型配置
- `DELETE /api/models/:id` - 删除模型配置

### [S8.2] WebSocket API

- `ws://localhost:PORT/ws/agent/:id` - Agent状态实时更新
- `ws://localhost:PORT/ws/task/:id` - 任务进度实时更新
- `ws://localhost:PORT/ws/animation` - 动画数据实时更新

## [S9] Installation Scripts

### [S9.1] Windows PowerShell Script (install.ps1)

功能：
1. 自动检测Go、Node.js、npm环境
2. 自动安装必要的依赖
3. 配置向导
4. 一键启动

### [S9.2] Linux/macOS Shell Script (install.sh)

功能：
1. 自动检测Go、Node.js、npm环境
2. 自动安装必要的依赖
3. 配置向导
4. 一键启动

## [S10] Security Considerations

1. **API密钥安全**：加密存储大模型API密钥
2. **本地访问控制**：仅允许本地访问
3. **数据加密**：敏感数据加密存储
4. **日志脱敏**：日志中不记录敏感信息

## [S11] Performance Requirements

1. **响应时间**：API响应时间 < 100ms
2. **并发支持**：支持至少10个并发agent
3. **内存使用**：空闲状态 < 100MB，运行状态 < 500MB
4. **启动时间**：应用启动时间 < 5秒

## [S12] Testing Strategy

1. **单元测试**：核心组件的单元测试
2. **集成测试**：组件间集成测试
3. **端到端测试**：完整流程测试
4. **性能测试**：负载和压力测试

## [S13] Deployment

### [S13.1] 开发环境
- Go 1.21+
- Node.js 18+
- npm 9+
- Wails 2.0+

### [S13.2] 生产环境
- 单个可执行文件（Wails打包）
- SQLite数据库文件
- 配置文件

## [S14] Future Enhancements

1. **插件系统**：支持自定义工具和插件
2. **多用户支持**：支持多用户协作
3. **云端同步**：支持项目云端同步
4. **更多模型**：支持更多大模型提供商
5. **高级动画**：3D动画和更丰富的可视化效果
