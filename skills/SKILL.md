---
name: celo
description: >-
  Use the celo CLI for GitLab merge request creation and review discussion management
  (list, filter, reply, resolve/unresolve, comment), MD5 checksums, password generation,
  interactive .env switching, TCP port diagnostics, Docker image verification,
  HTTP concurrency benchmarking, VSCode Server management, and git branch sync.
  Trigger when the user asks to run celo commands, create or review GitLab MRs,
  resolve MR review comments, check ports or Docker images, or benchmark HTTP APIs.
---

# Celo Skill

`celo` 是一个 Go 编写的开发效率 CLI，支持 GitLab MR 创建与 review 讨论管理、环境切换、端口检查、MD5、密码生成、Docker 镜像验证、HTTP 并发压测、Git 分支同步等。

## 前置条件

1. 已安装 `celo` 并加入 `PATH`：

   ```bash
   go install github.com/heguangyu1989/celo@latest
   ```

2. 将本文件（`skills/SKILL.md`）安装到 Agent 的 skills 目录下（目录名为 `celo`），例如：
   - Claude Code：`~/.claude/skills/celo/`（全局）或 `<project>/.claude/skills/celo/`（项目级）
   - Codex / omp / 通用 Agent：`~/.agents/skills/celo/` 或 `<project>/.agents/skills/celo/`

## 配置

GitLab 相关命令需要 personal access token：

```yaml
# ~/.celo.yaml（默认路径，可用 --config 指定其他文件）
gitlab_token: "glpat-xxxxxxxxxxxxxxxxxxxx"
```

token 至少需要 `read_api` 权限；创建 MR、回复评论、resolve 线程需要 `api` 权限。

## 常用命令速查

| 命令 | 说明 |
|---|---|
| `celo info` | 显示构建信息 |
| `celo merge --src <branch> --dst <branch> --title <title> [--tags tag1,tag2]` | 创建 GitLab MR |
| `celo mr comments <mr-iid>` | 列出 MR 讨论/评论 |
| `celo mr reply <mr-iid> <discussion-id> <body>` | 回复指定 discussion |
| `celo mr resolve <mr-iid> <discussion-id>` | 标记 discussion 为已解决 |
| `celo mr unresolve <mr-iid> <discussion-id>` | 取消已解决标记 |
| `celo mr comment <mr-iid> <body>` | 在 MR 下新增顶层评论 |
| `celo env [path]` | 交互式切换 `.env` 文件 |
| `celo net port [port/range...]` | 检查 TCP 端口占用 |
| `celo docker check [images...]` | 验证 Docker 镜像是否存在 |
| `celo bench http <url>` | HTTP 并发请求压测（`-n` 总请求数，`-c` 并发数，`-o` 报告路径） |
| `celo sync` | 切回 master/main、拉取最新并清理已删除分支 |

## 读取 review 评论

### 读取全部讨论

```bash
celo mr comments 123 --output json
```

### 只看某个机器人/用户的评论

```bash
celo mr comments 123 --author reviewer-bot --output json
```

### 只看未解决的可解决讨论（过滤掉系统备注和普通顶层评论）

```bash
celo mr comments 123 --open-only --output json
```

### 组合过滤并输出 YAML

```bash
celo mr comments 123 --author reviewer-bot --open-only --output yaml
```

## 回复与解决 review 意见

从 `celo mr comments` 的 JSON/YAML 输出里拿到 `id`（discussion ID），然后：

```bash
# 回复某条 review 评论
celo mr reply 123 <discussion-id> "已修复，见最新 commit"

# 解决该 discussion
celo mr resolve 123 <discussion-id>

# 如果误判，可以取消解决
celo mr unresolve 123 <discussion-id>
```

## 在 MR 下发表顶层评论

```bash
celo mr comment 123 "本次改动已完成自测，请 review。"
```

## 典型工作流：处理机器人 review

1. 进入对应代码仓库目录（`celo` 通过 `git config remote.origin.url` 识别 GitLab 项目）。
2. 拉取指定机器人的未解决 review 评论：

   ```bash
   celo mr comments 123 --author reviewer-bot --open-only --output json
   ```

3. 按每条评论的 `position.new_path` / `position.new_line` 定位代码并修改。
4. 修改后回复并解决：

   ```bash
   celo mr reply 123 <discussion-id> "已按建议修复"
   celo mr resolve 123 <discussion-id>
   ```

## 输出格式

`celo mr comments` 支持三种 `--output`：

- `json`（默认）：结构化 JSON，适合程序解析
- `yaml`：YAML 格式
- `table`：纯文本表格，每行一条 discussion，列依次为 `discussion-id`、`resolved/open/note`、`author`、`file:line`、`body`（截断到 120 字符）

## 注意事项

- 所有 GitLab 命令都必须在目标代码仓库目录下执行，因为 project ID 是从 `remote.origin.url` 解析的。
- 支持 HTTPS/SSH 两种 remote 格式；最终 API 请求使用 HTTPS。
- token 只通过 `PRIVATE-TOKEN` header 发送，不会出现在 URL 或日志中。
