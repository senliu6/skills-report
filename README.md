# Skills Report

一个本地优先的 AI Skill 管理工具，支持 CLI 和 Web UI，可在局域网内共享和推送 skill 文件。

## 功能

- **增删改查**：通过 CLI 或 Web UI 管理 skill 条目
- **搜索过滤**：按关键词、分类、标签搜索
- **导入导出**：支持 `.zip` / `.tar.gz` / `.md` 格式
- **局域网分享**：在 Web UI 点击"分享"获取局域网下载链接
- **局域网推送**：其他设备无需安装任何工具，用 `curl` 即可上传 skill

## 快速开始

```bash
# 安装依赖并启动（前端构建 + Go 服务）
./dev.sh
```

默认端口 `8081`，启动后会打印本机局域网地址和推送命令。

## CLI 用法

```bash
skills add --title "My Skill" --category "ai" --description "..."
skills list
skills search --keyword react
skills serve --port 8080
```

## 局域网推送

服务启动后终端会打印推送命令，其他设备直接复制运行：

```bash
curl -X POST http://<LAN_IP>:8081/api/import -F "file=@./your-skill.zip"
```

支持 `.zip`、`.tar.gz`、`.md` 文件。

## 技术栈

- **后端**：Go 标准库
- **前端**：React + TypeScript + Vite + Tailwind CSS
