# Requirements Document

## Introduction

为 Skills Repository CLI 工具提供一个 Web UI，包含 Go REST API 后端和 React 前端。用户可以通过浏览器完成 Skills 的浏览、搜索、添加、编辑、删除和导出操作，无需使用命令行。

## Glossary

- **Web UI**: 基于浏览器的图形界面
- **REST API**: Go 后端提供的 HTTP JSON 接口
- **Skill**: 一个可复用的技能单元（与现有 CLI 定义一致）
- **Frontend**: React 单页应用
- **Backend**: Go HTTP 服务器，复用现有 manager/search/exporter 逻辑

## Requirements

### Requirement 1: Go REST API 后端

**User Story:** As a developer, I want a REST API that exposes all skill management operations, so that the frontend can interact with the skills repository.

#### Acceptance Criteria

1. THE API SHALL expose a `GET /api/skills` endpoint that returns all skills as a JSON array
2. THE API SHALL expose a `GET /api/skills/:id` endpoint that returns a single skill by ID
3. THE API SHALL expose a `POST /api/skills` endpoint that creates a new skill from a JSON body
4. THE API SHALL expose a `PUT /api/skills/:id` endpoint that updates an existing skill
5. THE API SHALL expose a `DELETE /api/skills/:id` endpoint that deletes a skill
6. THE API SHALL expose a `GET /api/skills/search` endpoint that accepts `keyword`, `category`, and `tags` query parameters
7. THE API SHALL expose a `POST /api/skills/:id/export` endpoint that exports a skill's files as a zip download
8. THE API SHALL expose a `GET /api/export` endpoint that exports the entire repository as a zip download
9. WHEN a request contains invalid data, THE API SHALL return a 400 status with a descriptive error message
10. WHEN a requested skill does not exist, THE API SHALL return a 404 status with a descriptive error message
11. THE API SHALL include CORS headers to allow requests from the frontend development server

### Requirement 2: 技能浏览与搜索

**User Story:** As a developer, I want to browse and search my skills in a web interface, so that I can quickly find what I need.

#### Acceptance Criteria

1. WHEN the user opens the web UI, THE Frontend SHALL display a list of all skills with title, category, tags, and rating
2. WHEN the user types in the search box, THE Frontend SHALL filter skills by keyword in real time
3. WHEN the user selects a category filter, THE Frontend SHALL show only skills matching that category prefix
4. WHEN the user selects tag filters, THE Frontend SHALL show only skills containing all selected tags
5. WHEN no skills match the filters, THE Frontend SHALL display a descriptive empty state message
6. WHEN the user clicks on a skill, THE Frontend SHALL display the full skill details including description, compatibility, version, and usage count

### Requirement 3: 技能管理（增删改）

**User Story:** As a developer, I want to add, edit, and delete skills through the web interface, so that I can manage my repository without using the CLI.

#### Acceptance Criteria

1. WHEN the user clicks "Add Skill", THE Frontend SHALL display a form with fields for title, category, description, tags, compatibility, and rating
2. WHEN the user submits a valid add form, THE Frontend SHALL call the API and display the new skill in the list
3. WHEN the user submits an add form with missing required fields, THE Frontend SHALL display inline validation errors without calling the API
4. WHEN the user clicks "Edit" on a skill, THE Frontend SHALL display a pre-filled form with the skill's current values
5. WHEN the user submits a valid edit form, THE Frontend SHALL call the API and reflect the updated values in the list
6. WHEN the user clicks "Delete" on a skill, THE Frontend SHALL display a confirmation dialog before calling the API
7. WHEN a delete is confirmed, THE Frontend SHALL remove the skill from the list after a successful API response

### Requirement 4: 导出功能

**User Story:** As a developer, I want to export skills or the entire repository from the web UI, so that I can back up or share my skills.

#### Acceptance Criteria

1. WHEN the user clicks "Export" on a skill, THE Frontend SHALL trigger a zip file download of that skill's files
2. WHEN the user clicks "Export All", THE Frontend SHALL trigger a zip file download of the entire repository
3. WHEN an export is triggered, THE Frontend SHALL show a loading indicator until the download begins

### Requirement 5: Web 服务器启动命令

**User Story:** As a developer, I want to start the web UI with a single CLI command, so that I can access it easily.

#### Acceptance Criteria

1. THE CLI SHALL provide a `skills serve` command that starts the HTTP server
2. WHEN the `serve` command is run, THE Server SHALL listen on port 8080 by default
3. WHERE a `--port` flag is provided, THE Server SHALL listen on the specified port
4. WHEN the server starts, THE Server SHALL print the URL to the console
5. THE Server SHALL serve the compiled frontend static files from an embedded filesystem
