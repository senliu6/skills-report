# Requirements Document

## Introduction

一个个人 skills 仓库系统，用于收集、组织和复用开发技能片段（代码模板、工具函数、配置文件、最佳实践等），方便在新项目中快速查找和使用。

## Glossary

- **Skill**: 一个可复用的技能单元，包含代码片段、配置、说明文档等
- **Category**: Skill 的分类（如：前端、后端、DevOps、算法等）
- **Tag**: 用于描述 Skill 的关键词标签
- **Registry**: Skills 的索引/注册表，记录所有 Skill 的元数据
- **Template**: 可直接复制使用的代码模板
- **Snippet**: 较小的代码片段，通常是单个函数或配置块

## Requirements

### Requirement 1: Skill 的组织与存储

**User Story:** As a developer, I want to organize my skills in a structured way, so that I can easily find and reuse them in future projects.

#### Acceptance Criteria

1. THE Registry SHALL store each Skill with a unique identifier, title, description, category, and tags
2. THE Registry SHALL support hierarchical categories (e.g., frontend/react, backend/nodejs)
3. WHEN a new Skill is added, THE Registry SHALL validate that required fields (title, category, description) are present
4. THE Registry SHALL support multiple file types per Skill (code files, config files, README)
5. WHEN a Skill is stored, THE Registry SHALL record the creation date and last updated date

### Requirement 2: Skill 的检索与查找

**User Story:** As a developer, I want to search and filter skills by keyword, category, or tag, so that I can quickly locate the right skill for my current project.

#### Acceptance Criteria

1. WHEN a user searches by keyword, THE Registry SHALL return all Skills whose title, description, or tags contain the keyword
2. WHEN a user filters by category, THE Registry SHALL return only Skills belonging to that category or its sub-categories
3. WHEN a user filters by tag, THE Registry SHALL return all Skills that include the specified tag
4. WHEN no results are found, THE Registry SHALL return an empty list and a descriptive message
5. THE Registry SHALL support combining multiple filters (keyword + category + tag) in a single query

### Requirement 3: Skill 的使用与复制

**User Story:** As a developer, I want to quickly copy or export a skill into my new project, so that I can start using it without manual setup.

#### Acceptance Criteria

1. WHEN a user selects a Skill, THE Registry SHALL display the full content including code, configuration, and usage instructions
2. WHEN a user exports a Skill, THE Registry SHALL copy the Skill's files to a specified target directory
3. IF the target directory already contains files with the same name, THEN THE Registry SHALL prompt the user before overwriting
4. WHEN a Skill is exported, THE Registry SHALL record the export event with a timestamp

### Requirement 4: Skill 的元数据管理

**User Story:** As a developer, I want to maintain metadata for each skill, so that I can track its quality, usage frequency, and compatibility.

#### Acceptance Criteria

1. THE Registry SHALL track how many times each Skill has been exported/used
2. WHEN a Skill is updated, THE Registry SHALL increment its version number
3. THE Registry SHALL support a compatibility field indicating supported languages, frameworks, or environments
4. THE Registry SHALL support a quality rating (1-5) for each Skill

### Requirement 5: Skill 的增删改

**User Story:** As a developer, I want to add, update, and remove skills from the repository, so that I can keep the repository current and relevant.

#### Acceptance Criteria

1. WHEN a user adds a new Skill, THE Registry SHALL create the necessary directory structure and metadata file
2. WHEN a user updates a Skill, THE Registry SHALL update the metadata and increment the version
3. WHEN a user deletes a Skill, THE Registry SHALL remove all associated files and update the Registry index
4. IF a Skill to be deleted does not exist, THEN THE Registry SHALL return a descriptive error message

### Requirement 6: 数据持久化

**User Story:** As a developer, I want the repository data to persist across sessions, so that my skills are always available.

#### Acceptance Criteria

1. THE Registry SHALL persist all Skill metadata to a structured file format (JSON or YAML)
2. WHEN the Registry is loaded, THE Registry SHALL read and validate all persisted metadata
3. IF the persisted data is corrupted or invalid, THEN THE Registry SHALL report the error and load only valid entries
4. THE Registry SHALL support exporting the entire repository as a portable archive
