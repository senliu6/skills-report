# Design Document: Web UI for Skills Repository

## Overview

为现有的 Skills Repository CLI 工具添加 Web UI 支持。方案是在 Go 后端新增一个 HTTP API 层，复用已有的 `manager`、`search`、`exporter` 包，同时提供一个 React 单页应用作为前端。前端编译产物通过 Go 的 `embed` 机制内嵌到二进制文件中，用户只需运行 `skills serve` 即可启动完整的 Web 服务。

## Architecture

```mermaid
graph TD
    Browser[Browser / React SPA] -->|HTTP JSON| API[Go HTTP API Server]
    API --> SkillManager[manager package]
    API --> SearchEngine[search package]
    API --> Exporter[exporter package]
    SkillManager --> Registry[registry package]
    SearchEngine --> Registry
    Exporter --> FileSystem[(~/.skills/)]
    Registry --> FileSystem

    CLI[skills serve command] -->|starts| API
    API -->|embeds| StaticFiles[web/dist/ embedded]
    Browser -->|served from| StaticFiles
```

## Components and Interfaces

### Go HTTP API Server (`api` package)

新增 `api/` 包，使用标准库 `net/http` + `encoding/json` 实现，不引入额外框架，保持依赖简洁。

路由表：

| Method | Path | 说明 |
|--------|------|------|
| GET | /api/skills | 列出所有 skills |
| GET | /api/skills/search | 搜索（query: keyword, category, tags） |
| GET | /api/skills/:id | 获取单个 skill |
| POST | /api/skills | 创建 skill |
| PUT | /api/skills/:id | 更新 skill |
| DELETE | /api/skills/:id | 删除 skill |
| POST | /api/skills/:id/export | 导出单个 skill 为 zip |
| GET | /api/export | 导出整个仓库为 zip |
| GET | /* | 服务前端静态文件（SPA fallback） |

CORS 中间件对所有 `/api/*` 请求添加 `Access-Control-Allow-Origin: *` 头，支持前端开发服务器跨域调用。

### React 前端 (`web/` 目录)

使用 Vite + React + TypeScript 构建。UI 库选用 Tailwind CSS（无需额外组件库，保持轻量）。

页面结构：
- **SkillList**：主页面，左侧过滤面板（keyword/category/tags），右侧 skill 卡片列表
- **SkillDetail**：点击 skill 后展开的详情抽屉/模态框
- **SkillForm**：添加/编辑表单（复用同一组件，通过 props 区分模式）
- **ExportButton**：触发下载的按钮组件

前端通过 `fetch` 调用 `/api/*` 接口，开发时通过 Vite proxy 转发到 Go 服务器（`:8080`）。

### `skills serve` 命令 (`cmd/serve.go`)

新增 Cobra 子命令，启动 HTTP 服务器：

```
skills serve [--port 8080]
```

Go 使用 `//go:embed web/dist` 将编译好的前端静态文件内嵌到二进制中。

## Data Models

API 使用现有的 `types.SkillMeta` 作为 JSON 传输格式，字段名与现有 JSON tag 一致。

### API Request/Response

**POST /api/skills** 请求体（省略 id/createdAt/updatedAt/version，由服务端生成）：
```json
{
  "title": "React useDebounce",
  "description": "防抖 hook",
  "category": "frontend/react",
  "tags": ["hook", "performance"],
  "compatibility": ["react>=16.8"],
  "rating": 4
}
```

**错误响应**（统一格式）：
```json
{
  "error": "title is required"
}
```

**搜索请求**：`GET /api/skills/search?keyword=debounce&category=frontend&tags=hook,performance`

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Property 1: API CRUD round trip
*For any* valid skill metadata, POSTing it to `/api/skills` and then GETting by the returned ID should return an equivalent skill with all submitted fields intact.
**Validates: Requirements 1.1, 1.2, 1.3**

Property 2: API update reflects changes
*For any* existing skill and a valid update payload, PUTting to `/api/skills/:id` and then GETting the same ID should return the updated field values.
**Validates: Requirements 1.4**

Property 3: API delete removes skill
*For any* existing skill, DELETEing `/api/skills/:id` should result in a subsequent GET returning 404.
**Validates: Requirements 1.5**

Property 4: API search results satisfy all filters
*For any* search query with keyword/category/tags, all skills returned by `/api/skills/search` should satisfy every specified filter condition simultaneously.
**Validates: Requirements 1.6**

Property 5: Invalid input returns 400
*For any* POST or PUT request with missing required fields (title, category, or description), the API should return HTTP 400 with an error message.
**Validates: Requirements 1.9**

Property 6: Non-existent skill returns 404
*For any* random UUID not present in the registry, GET/PUT/DELETE on `/api/skills/:id` should return HTTP 404.
**Validates: Requirements 1.10**

## Error Handling

| 场景 | HTTP 状态码 | 响应体 |
|------|------------|--------|
| 缺少必填字段 | 400 | `{"error": "title is required"}` |
| Skill 不存在 | 404 | `{"error": "skill not found: <id>"}` |
| 服务器内部错误 | 500 | `{"error": "internal server error"}` |
| 导出目录创建失败 | 500 | `{"error": "..."}` |

## Testing Strategy

### 单元测试

- 测试各 API handler 的正常路径和错误路径
- 使用 `httptest.NewRecorder()` 和 `httptest.NewServer()` 进行 handler 级别测试
- 测试 CORS 中间件是否正确添加响应头
- 测试路由解析（ID 提取、query 参数解析）

### 属性测试（Property-Based Testing）

使用 `pgregory.net/rapid`，每个属性测试最少 100 次迭代。

每个属性测试用注释标注对应的设计属性：
```go
// Feature: web-ui, Property 1: API CRUD round trip
```

**生成器策略**：
- 生成随机合法 SkillMeta（非空 title/category/description，随机 tags/rating）
- 生成随机无效 SkillMeta（缺少 title 或 category 或 description）
- 生成随机 UUID（不在 registry 中）用于 404 测试

### 前端测试

- 使用 Vitest + React Testing Library 进行组件单元测试
- 测试表单验证逻辑（空字段提交被阻止）
- 测试搜索过滤的 UI 状态变化
- 使用 `msw`（Mock Service Worker）模拟 API 响应

### 测试覆盖目标

- 后端：所有 API handler 的正常路径 + 6 个设计属性
- 前端：核心组件的渲染和交互逻辑
