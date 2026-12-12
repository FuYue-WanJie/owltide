# 阶段 3 设计：跨会话记忆（P2b-M9/M10，2026-12-12）

依据：`docs/design/p2b.md` §4 与总任务书 §五。

## 1. 数据结构

- 新包 `core/memory`：
  - `Entry{ID, Scope, Project, Tags, Created, Updated, Source, Status, Body, Path}`，
    Markdown frontmatter + 一行正文（`kind: memory`）。
  - `Store{Root, WorkDir, Now}`：`Save` / `Forget` / `Prune` / `List` / `Get` / `Render` / `ApplyToSystem`。
  - `ProjectKey(workDir)` = sha256(abs workdir) 前 12 位十六进制：project 记忆绑定工作目录。
  - `DefaultLimit = 20`，`InjectBudget = 4000` 字符。
- 工具 `SaveTool`（memory_save）与 `ForgetTool`（memory_forget），声明 `CapWrites`。

## 2. 写入位置

- 记忆文件：`~/.owltide/memory/<scope>/<id>.md`（沿用已有 `memory/` 目录；scope = project|user，
  project 的绑定哈希写在 frontmatter 的 `project` 字段）。
- 注入：系统提示尾部追加 `## Relevant memories` 块，进程启动时定型一次（进稳定前缀，中途不换）。
- 审计：decisions.jsonl 的 `memory_save` / `memory_forget`（只有 id/scope，无正文）。
- 配置层提交：save/forget/prune 后 store auto-commit，`owltide changes` 可见。
- serve：`GET /api/memories` 只读投影（id/scope/project/tags/status/created/updated，无正文）。

## 3. 与现有机制的关系

- **权限服务**：memory_save 走 kind=memory_save（auto 下立即同意）。非 auto 时终端提示，
  超时按拒绝处理（与危险命令同一语义）。memory_forget 不需要审批，但锁定项一律拒绝。
- **锁**：锁 id 形如 `memory:<id>.md`（架构 §5.1），`owltide lock memory:mem-...md` 保护。
- **guard**：`memory/**/*.md` 加入受保护集合（run_shell 直接改会被回滚）。
- **sessionlog**：memory_save 调用作为普通工具消息记录。
- **子代理**：只读到注入块，没有 memory_* 工具（工具只注册在主代理 registry）。
- **去重**：同 scope（及同 project）下正文 sha256 相同即拒绝（幂等）。
- **注入选择**：active 且（user 或 project 匹配当前工作目录）；超过 20 条按 tags 与任务词的
  字面重叠度 top-K，再按 4000 字符预算截断（最新优先）。

## 4. 测试清单

- 保存与去重（跨 scope 不去重）、参数校验。
- 注入只含本项目 + user 记忆，archived 不注入。
- 超限保留 20 条；tags 命中任务词的旧条目在 top-K 中胜出；总预算上限。
- 锁定 memory 不能 forget；软删除保留文件；prune 清理归档。
- Render 两次字节一致（前缀稳定），ApplyToSystem 只追加。
- memory_save：auto 不提示直接保存且事件无正文；非 auto 提示拒绝/同意两路。
- memory_forget 工具的锁检查。
- serve `/api/memories` 形状。
- CLI：list / forget / prune 冒烟。

## 5. 偏离

- p2b 设计写的是 `memories/<scope>/`；实现沿用仓库已有布局的 `memory/<scope>/`
  （`store.Dirs`、guard、auto-commit 都已覆盖该目录，避免两套目录）。
- p2b 说 `memory_save` 走「待审批队列，可选本会话自动同意」；本实现沿用既有权限服务语义：
  终端 y/N 审批，auto 模式立即同意，超时拒绝。会话级 allow 未用于 memory_save
  （permission service 的 allows 只覆盖命令签名）。
