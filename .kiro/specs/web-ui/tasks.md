# Implementation Plan: Web UI

## Overview

按照从后端 API 到前端 UI 的顺序实现，先让 API 可用并通过测试，再构建前端，最后集成 `skills serve` 命令。

## Tasks

- [x] 1. 搭建 Go HTTP API 框架
  - 新建 `api/` 包，实现 `NewRouter()` 返回 `http.Handler`
  - 实现 CORS 中间件，为所有 `/api/*` 请求添加 `Access-Control-Allow-Origin: *`
  - 实现统一的 JSON 响应辅助函数 `writeJSON` 和 `writeError`
  - 实现路由分发（基于 `net/http` 的 `ServeMux` 或手动路径匹配）
  - _Requirements: 1.1, 1.9, 1.11_

- [x] 2. 实现 Skills CRUD API handlers
  - [x] 2.1 实现 `GET /api/skills` 和 `GET /api/skills/:id`
    - 调用 `registry.Load()` 返回所有 skills
    - 按 ID 查找单个 skill，不存在时返回 404
    - _Requirements: 1.1, 1.2, 1.10_

  - [x] 2.2 为 GET 接口写属性测试
    - **Property 1: API CRUD round trip**（GET 部分）
    - **Validates: Requirements 1.1, 1.2**

  - [x] 2.3 实现 `POST /api/skills`
    - 解析 JSON body，调用 `manager.AddSkill()`
    - 缺少必填字段时返回 400
    - _Requirements: 1.3, 1.9_

  - [x] 2.4 为 POST 接口写属性测试
    - **Property 1: API CRUD round trip**（POST 部分）
    - **Property 5: Invalid input returns 400**
    - **Validates: Requirements 1.3, 1.9**

  - [x] 2.5 实现 `PUT /api/skills/:id` 和 `DELETE /api/skills/:id`
    - PUT 调用 `manager.UpdateSkill()`，DELETE 调用 `manager.DeleteSkill()`
    - 不存在时返回 404
    - _Requirements: 1.4, 1.5, 1.10_

  - [x] 2.6 为 PUT/DELETE 接口写属性测试
    - **Property 2: API update reflects changes**
    - **Property 3: API delete removes skill**
    - **Property 6: Non-existent skill returns 404**
    - **Validates: Requirements 1.4, 1.5, 1.10**

- [x] 3. 实现搜索和导出 API handlers
  - [x] 3.1 实现 `GET /api/skills/search`
    - 解析 `keyword`、`category`、`tags` query 参数
    - 调用 `search.Search()` 返回结果
    - _Requirements: 1.6_

  - [x] 3.2 为搜索接口写属性测试
    - **Property 4: API search results satisfy all filters**
    - **Validates: Requirements 1.6**

  - [x] 3.3 实现 `POST /api/skills/:id/export` 和 `GET /api/export`
    - 单个 skill 导出：将文件打包为 zip，设置 `Content-Disposition: attachment` 响应头
    - 全量导出：调用 `exporter.Archive()` 写入临时文件后流式返回
    - _Requirements: 1.7, 1.8_

- [x] 4. Checkpoint - 确保后端测试通过
  - 运行 `go test ./api/...`，确保所有测试通过，如有问题请告知。

- [x] 5. 初始化 React 前端项目
  - 在 `web/` 目录下使用 Vite 初始化 React + TypeScript 项目
  - 配置 Tailwind CSS
  - 配置 Vite dev proxy：`/api` → `http://localhost:8080`
  - 创建 `src/api.ts`，封装所有 API 调用函数
  - _Requirements: 2.1_

- [x] 6. 实现前端核心页面
  - [x] 6.1 实现 SkillList 页面
    - 展示所有 skills 的卡片列表（title、category、tags、rating）
    - 左侧过滤面板：keyword 输入框、category 下拉、tags 多选
    - 空状态提示
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

  - [x] 6.2 实现 SkillDetail 抽屉/模态框
    - 点击 skill 卡片后展示完整详情
    - 显示 description、compatibility、version、usageCount
    - 包含 Edit 和 Delete 按钮
    - _Requirements: 2.6_

  - [x] 6.3 实现 SkillForm 组件（添加/编辑）
    - 字段：title、category、description、tags（逗号分隔输入）、compatibility、rating（1-5）
    - 前端必填字段验证，缺失时显示 inline 错误，不调用 API
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

  - [x] 6.4 实现删除确认和导出功能
    - 删除前弹出确认对话框
    - 导出按钮触发文件下载，显示 loading 状态
    - _Requirements: 3.6, 3.7, 4.1, 4.2, 4.3_

- [x] 7. 实现 `skills serve` 命令并集成前端
  - 新建 `cmd/serve.go`，注册 `serve` 子命令，支持 `--port` flag
  - 在 `api/` 包根目录添加 `//go:embed web/dist` 嵌入前端静态文件
  - 配置静态文件服务：`/api/*` 路由到 API handler，其余路由返回 `index.html`（SPA fallback）
  - 启动时打印 `Serving at http://localhost:<port>` 到控制台
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

- [x] 8. Final Checkpoint - 确保所有测试通过
  - 运行 `go test ./...` 和 `npm test --run`（在 `web/` 目录），确保所有测试通过，如有问题请告知。

## Notes

- 后端不引入第三方 HTTP 框架，使用标准库 `net/http`
- 前端开发时通过 Vite proxy 访问 Go API，生产时由 Go 直接 serve 静态文件
- 属性测试使用 `pgregory.net/rapid`，每个属性测试最少 100 次迭代
- 前端测试使用 Vitest + React Testing Library
- 标记 `*` 的子任务为可选（测试相关），可跳过以加快 MVP 进度
