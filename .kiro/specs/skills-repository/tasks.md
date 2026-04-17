# Implementation Plan: Skills Repository

## Overview

使用 Go 实现一个本地 CLI 技能仓库工具。按照从核心数据层到 CLI 接口的顺序逐步构建，每个阶段都有测试验证。

## Tasks

- [x] 1. 初始化项目结构与核心类型定义
  - 初始化 Go module（`go mod init`）
  - 定义 `SkillMeta` 结构体，包含所有元数据字段
  - 定义 `SkillIndex`、`SearchQuery`、`ExportResult` 等核心类型
  - 引入 `github.com/google/uuid` 用于 ID 生成
  - 引入 `pgregory.net/rapid` 作为属性测试库
  - _Requirements: 1.1, 1.4, 4.3, 4.4_

- [x] 2. 实现 Registry（数据持久化层）
  - [x] 2.1 实现 Registry 的 Load/Save 功能
    - 实现从 `~/.skills/registry.json` 读取并反序列化 `SkillIndex`
    - 实现将 `SkillIndex` 序列化并写入 `registry.json`
    - 处理文件不存在时自动初始化空 Registry 的逻辑
    - _Requirements: 6.1, 6.2_

  - [x] 2.2 为 Registry 序列化写属性测试
    - **Property 8: Registry serialization round trip**
    - 生成随机 `SkillIndex`，序列化后反序列化，验证结果等价
    - **Validates: Requirements 6.1, 6.2**

  - [x] 2.3 实现损坏数据的容错处理
    - 当 registry.json 包含无效条目时，跳过无效条目并加载有效条目
    - 返回包含错误详情的警告信息
    - _Requirements: 6.3_

- [x] 3. 实现 SkillManager（CRUD 操作）
  - [x] 3.1 实现 AddSkill
    - 验证必填字段（title、category、description）
    - 生成 UUID 作为 Skill ID
    - 在 `~/.skills/skills/<id>/` 创建目录
    - 写入 `skill.json` 元数据文件
    - 更新 Registry 索引
    - 设置 `createdAt`、`updatedAt`、初始 version 为 `"1.0.0"`
    - _Requirements: 1.1, 1.3, 1.5, 5.1_

  - [x] 3.2 为 AddSkill 写属性测试
    - **Property 1: Add then retrieve round trip**
    - 生成随机合法 SkillMeta，add 后 get，验证所有字段一致
    - **Validates: Requirements 1.1, 1.3, 6.1**

  - [x] 3.3 为无效输入写属性测试
    - **Property 10: Invalid input rejection**
    - 生成缺少必填字段的 SkillMeta，验证 AddSkill 返回错误
    - **Validates: Requirements 1.3**

  - [x] 3.4 实现 UpdateSkill
    - 更新指定字段，自动递增 patch 版本号（如 1.0.0 → 1.0.1）
    - 更新 `updatedAt` 时间戳
    - 同步更新 Registry 索引
    - _Requirements: 4.2, 5.2_

  - [x] 3.5 为 UpdateSkill 写属性测试
    - **Property 7: Version increments on update**
    - 生成随机 Skill，执行 update，验证新版本号 > 旧版本号
    - **Validates: Requirements 4.2**

  - [x] 3.6 实现 DeleteSkill
    - 删除 `~/.skills/skills/<id>/` 目录及所有文件
    - 从 Registry 索引中移除该条目
    - 若 ID 不存在，返回 `SkillNotFoundError`
    - _Requirements: 5.3, 5.4_

  - [x] 3.7 为 DeleteSkill 写属性测试
    - **Property 5: Delete removes from registry**
    - 生成随机 Skill，add 后 delete，验证 get 返回 not found
    - **Validates: Requirements 5.3**

- [x] 4. Checkpoint - 确保所有测试通过
  - 运行 `go test ./...`，确保所有测试通过，如有问题请告知。

- [x] 5. 实现 SearchEngine（检索功能）
  - [x] 5.1 实现关键词搜索
    - 在 title、description、tags 中进行大小写不敏感的子串匹配
    - _Requirements: 2.1_

  - [x] 5.2 为关键词搜索写属性测试
    - **Property 2: Search keyword containment**
    - 生成随机 Registry 和关键词，验证所有返回结果都包含该关键词
    - **Validates: Requirements 2.1**

  - [x] 5.3 实现分类过滤
    - 支持前缀匹配（查询 `frontend` 匹配 `frontend/react`）
    - _Requirements: 1.2, 2.2_

  - [x] 5.4 为分类过滤写属性测试
    - **Property 3: Category filter prefix match**
    - 生成随机 Registry 和分类前缀，验证所有返回结果的 category 都以该前缀开头
    - **Validates: Requirements 2.2**

  - [x] 5.5 实现标签过滤
    - 返回包含所有指定标签的 Skills（AND 逻辑）
    - _Requirements: 2.3_

  - [x] 5.6 为标签过滤写属性测试
    - **Property 4: Tag filter subset**
    - 生成随机 Registry 和标签列表，验证所有返回结果都包含全部指定标签
    - **Validates: Requirements 2.3**

  - [x] 5.7 实现组合过滤
    - 支持 keyword + category + tags 同时过滤（取交集）
    - _Requirements: 2.5_

  - [x] 5.8 为组合过滤写属性测试
    - **Property 9: Combined filter intersection**
    - 生成随机 Registry 和组合查询，验证所有返回结果同时满足所有条件
    - **Validates: Requirements 2.5**

- [x] 6. 实现 Exporter（导出功能）
  - [x] 6.1 实现单个 Skill 导出
    - 将 `~/.skills/skills/<id>/` 下的文件（除 skill.json 外）复制到目标目录
    - 导出后递增 `usageCount` 并更新 Registry
    - _Requirements: 3.1, 3.2, 4.1_

  - [x] 6.2 为导出写属性测试
    - **Property 6: Usage count monotonically increases**
    - 生成随机 Skill，执行多次 export，验证 usageCount 每次都递增
    - **Validates: Requirements 4.1**

  - [x] 6.3 实现文件冲突检测
    - 导出前检查目标目录是否存在同名文件
    - 返回冲突文件列表，由 CLI 层决定如何处理
    - _Requirements: 3.3_

  - [x] 6.4 实现全量仓库导出（archive）
    - 将整个 `~/.skills/` 目录打包为 `.zip` 文件
    - _Requirements: 6.4_

- [x] 7. 实现 CLI 命令接口
  - [x] 7.1 搭建 CLI 框架
    - 使用 `github.com/spf13/cobra` 搭建命令结构
    - 实现 `skills` 根命令和帮助信息

  - [x] 7.2 实现 `skills add` 命令
    - 支持 `--title`、`--category`、`--tags`、`--description`、`--compatibility`、`--rating` 参数
    - 支持通过 `--file` 参数附加文件到 Skill 目录
    - _Requirements: 1.1, 5.1_

  - [x] 7.3 实现 `skills search` 命令
    - 支持 `--keyword`、`--category`、`--tags` 参数
    - 以表格形式输出结果（id、title、category、tags、rating）
    - _Requirements: 2.1, 2.2, 2.3, 2.5_

  - [x] 7.4 实现 `skills list` 命令
    - 列出所有 Skills，支持 `--category` 过滤
    - _Requirements: 2.2_

  - [x] 7.5 实现 `skills use` 命令
    - 接受 skill-id 和 `--target` 目标目录参数
    - 处理文件冲突时提示用户确认
    - _Requirements: 3.1, 3.2, 3.3_

  - [x] 7.6 实现 `skills remove` 命令
    - 接受 skill-id，删除前提示用户确认
    - _Requirements: 5.3, 5.4_

  - [x] 7.7 实现 `skills export` 命令
    - 支持 `--output` 参数指定输出路径
    - _Requirements: 6.4_

- [x] 8. Final Checkpoint - 确保所有测试通过
  - 运行 `go test ./...`，确保所有测试通过，如有问题请告知。

## Notes

- 属性测试库使用 `pgregory.net/rapid`，每个属性测试最少 100 次迭代
- Skills 存储目录默认为 `~/.skills/`，可通过环境变量 `SKILLS_HOME` 覆盖
- 版本号格式为语义化版本（semver），更新时自动递增 patch 版本
