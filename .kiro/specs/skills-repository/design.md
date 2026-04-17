# Design Document: Skills Repository

## Overview

Skills Repository 是一个本地 CLI 工具，用于管理个人可复用的技能单元（代码片段、模板、配置文件等）。核心设计目标是：结构清晰、检索快速、使用简单。

整体采用文件系统作为存储后端，每个 Skill 是一个独立目录，配合一个中央索引文件（`registry.json`）实现快速检索。CLI 提供 `add`、`search`、`use`、`list`、`remove` 等命令。

## Architecture

```mermaid
graph TD
    CLI[CLI Interface] --> CommandRouter[Command Router]
    CommandRouter --> AddCmd[add command]
    CommandRouter --> SearchCmd[search command]
    CommandRouter --> UseCmd[use command]
    CommandRouter --> ListCmd[list command]
    CommandRouter --> RemoveCmd[remove command]

    AddCmd --> SkillManager[Skill Manager]
    SearchCmd --> SearchEngine[Search Engine]
    UseCmd --> Exporter[Exporter]
    ListCmd --> SkillManager
    RemoveCmd --> SkillManager

    SkillManager --> Registry[Registry]
    SearchEngine --> Registry
    Exporter --> FileSystem[File System]

    Registry --> RegistryFile[(registry.json)]
    SkillManager --> SkillStore[(skills/ directory)]
```

## Components and Interfaces

### CLI Interface

入口点，解析命令行参数并路由到对应命令处理器。

```
skills add --title "React useDebounce" --category frontend/react --tags hook,performance
skills search --keyword debounce --category frontend
skills list --category backend
skills use <skill-id> --target ./src/hooks
skills remove <skill-id>
skills export --output ./backup.zip
```

### Skill Manager

负责 Skill 的 CRUD 操作，维护文件系统目录结构，并同步更新 Registry。

接口：
- `addSkill(metadata, files) -> Skill`
- `updateSkill(id, metadata) -> Skill`
- `deleteSkill(id) -> void`
- `getSkill(id) -> Skill`
- `listSkills(filter?) -> Skill[]`

### Search Engine

基于 Registry 索引实现关键词、分类、标签的组合检索。

接口：
- `search(query: SearchQuery) -> Skill[]`

SearchQuery 结构：
```typescript
interface SearchQuery {
  keyword?: string;      // 匹配 title, description, tags
  category?: string;     // 支持前缀匹配（frontend 匹配 frontend/react）
  tags?: string[];       // 所有指定 tag 都必须存在
}
```

### Registry

中央索引，维护所有 Skill 的元数据，支持快速读写。

接口：
- `load() -> SkillIndex`
- `save(index: SkillIndex) -> void`
- `addEntry(skill: Skill) -> void`
- `removeEntry(id: string) -> void`
- `updateEntry(id: string, skill: Skill) -> void`

### Exporter

将指定 Skill 的文件复制到目标目录，处理文件冲突。

接口：
- `export(skillId: string, targetDir: string, options: ExportOptions) -> ExportResult`

## Data Models

### Skill Metadata (存储在 registry.json 中)

```typescript
interface SkillMeta {
  id: string;            // UUID，唯一标识
  title: string;         // 标题
  description: string;   // 描述
  category: string;      // 分类路径，如 "frontend/react"
  tags: string[];        // 标签列表
  compatibility: string[]; // 兼容环境，如 ["node>=18", "react>=17"]
  rating: number;        // 质量评分 1-5
  usageCount: number;    // 使用次数
  version: string;       // 语义化版本，如 "1.0.0"
  createdAt: string;     // ISO 8601
  updatedAt: string;     // ISO 8601
  files: string[];       // 包含的文件列表（相对路径）
}
```

### registry.json 结构

```json
{
  "version": "1",
  "skills": [
    {
      "id": "abc123",
      "title": "React useDebounce Hook",
      "description": "防抖 hook，适用于搜索输入场景",
      "category": "frontend/react",
      "tags": ["hook", "performance", "debounce"],
      "compatibility": ["react>=16.8"],
      "rating": 4,
      "usageCount": 3,
      "version": "1.0.0",
      "createdAt": "2024-01-01T00:00:00Z",
      "updatedAt": "2024-01-10T00:00:00Z",
      "files": ["useDebounce.ts", "README.md"]
    }
  ]
}
```

### 文件系统目录结构

```
~/.skills/
├── registry.json          # 中央索引
└── skills/
    ├── abc123/            # skill id 作为目录名
    │   ├── skill.json     # 完整元数据（含 description 等详细信息）
    │   ├── useDebounce.ts # 实际代码文件
    │   └── README.md      # 使用说明
    └── def456/
        ├── skill.json
        ├── nginx.conf
        └── README.md
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Property 1: Add then retrieve round trip
*For any* valid Skill metadata, after adding a Skill to the Registry, retrieving it by its ID should return an equivalent Skill with all fields intact.
**Validates: Requirements 1.1, 1.3, 6.1**

Property 2: Search keyword containment
*For any* keyword search query and Registry state, all returned Skills should have the keyword present in at least one of: title, description, or tags.
**Validates: Requirements 2.1**

Property 3: Category filter prefix match
*For any* category filter query, all returned Skills should have a category that starts with the queried category prefix.
**Validates: Requirements 2.2**

Property 4: Tag filter subset
*For any* tag filter query with one or more tags, all returned Skills should contain all of the specified tags.
**Validates: Requirements 2.3**

Property 5: Delete removes from registry
*For any* existing Skill, after deleting it, searching or retrieving by its ID should return no results.
**Validates: Requirements 5.3**

Property 6: Usage count monotonically increases
*For any* Skill, after each export operation, the usageCount should be strictly greater than before the export.
**Validates: Requirements 4.1**

Property 7: Version increments on update
*For any* Skill, after an update operation, the version number should be strictly greater than the previous version.
**Validates: Requirements 4.2**

Property 8: Registry serialization round trip
*For any* valid SkillIndex, serializing to JSON and deserializing should produce an equivalent SkillIndex with all entries intact.
**Validates: Requirements 6.1, 6.2**

Property 9: Combined filter intersection
*For any* combined search query (keyword + category + tags), all returned Skills should satisfy all specified filter conditions simultaneously.
**Validates: Requirements 2.5**

## Error Handling

| 场景 | 处理方式 |
|------|----------|
| 添加 Skill 时缺少必填字段 | 返回字段级别的错误信息，不创建文件 |
| 导出时目标目录文件冲突 | 提示用户选择：覆盖 / 跳过 / 取消 |
| 删除不存在的 Skill | 返回 `SkillNotFoundError` 并附带 ID |
| registry.json 损坏 | 报告损坏条目，跳过无效条目，加载有效条目 |
| 目标导出目录不存在 | 自动创建目录，或提示用户确认 |

## Testing Strategy

### 单元测试

- 测试 `SearchEngine` 的各种过滤组合
- 测试 `SkillManager` 的 CRUD 边界情况（空字段、重复 ID 等）
- 测试 `Registry` 的序列化/反序列化
- 测试版本号递增逻辑

### 属性测试（Property-Based Testing）

使用 **fast-check**（TypeScript/JavaScript PBT 库）进行属性测试，每个属性测试运行最少 100 次迭代。

每个属性测试用注释标注对应的设计属性：
```
// Feature: skills-repository, Property 1: Add then retrieve round trip
```

**生成器策略**：
- 生成随机 SkillMeta：随机 title（非空字符串）、随机 category（`a/b` 格式）、随机 tags 数组
- 生成随机 SearchQuery：随机选择是否包含 keyword/category/tags 字段
- 生成随机 SkillIndex：包含 0-50 个随机 Skill 的集合

### 测试覆盖目标

- 单元测试覆盖所有公共接口的正常路径和错误路径
- 属性测试覆盖 9 个设计属性
- 集成测试覆盖完整的 CLI 命令流程（add → search → use → remove）
