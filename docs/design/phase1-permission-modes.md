# 阶段 1 设计：权限模式与自动通行（2026-12-12）

依据：总任务书 §三（阶段 1）。四档模式 `read-only` / `workspace` / `full` / `auto`，
auto 下护栏照样生效。

## 1. 数据结构

- 新包 `core/permode`：
  - `type Mode string`：`read-only`、`workspace`、`full`、`auto`（空串按 `workspace` 处理，即现状行为）。
  - `Parse(string) (Mode, error)`：只收四档与别名（`yolo` → `auto`）。
  - `Autoer` 接口：`Service` 在 `Ask` 后询问「当前是否 auto」。由运行时持有可变模式，`/mode` 切换即时生效。
- `internal/perm.Service`：新增 `SetAutoer(Autoer)`；`Ask` 登记请求后若 auto：
  - `approval` / `plan_approval` / `memory_save` / `goal_unblock` → 立即 `resolve(approved, by="auto")`，照常写 `permission` 事件；
  - `ask_user` → 立即按超时语义回答 `agent.AskTimeoutMessage`（`Respond(..., by="auto")`）。
  - Channel 来源在 auto 判断之前就已被拒（现状逻辑不动）。
- 灾难命令集合 `core/tool/catastrophic.go`：`IsCatastrophicCommand(cmd) bool`。
  比 `IsRiskCommand` 小的硬拒绝子集：对 `/` 或 `$HOME` 根的递归删除、`mkfs`、对块设备的 `dd`、
  关机/重启、`git push --force` 到 `main`/`master`。沿用 `risk.go` 的静态求值与包装剥壳，
  动态参数 fail-closed（保守方向：判为灾难）。
- 执行器兜底：`agent.Options` 增加 `HardDeny func(toolName, args string) bool`，
  在主代理与子代理工具执行处调用；命中返回错误并写 `catastrophic_denied` 审计事件。auto 不能越过。

## 2. 写入位置

- 配置：`config.yaml` 的 `permissions.mode`（新字段）。
- 命令行：`--mode <名字>`、`--yolo`（= auto），优先级高于配置。
- 会话内切换：chat 的 `/mode <名字>` 斜杠命令；从低权限切到 auto 需要终端二次确认。
- 启动打印：终端一行当前模式；不是容器环境（无 `/.dockerenv`、`/run/.containerenv`、
  cgroup 无 docker/kubepods/lxc 特征）时加一行警告，不阻止。
- serve：`GET /api/perm/mode` 只读；模式变更走 `PublishMust("mode_changed", ...)` SSE。
- 决策日志：`mode_changed` 事件（`from`/`to`/`by`），不含其他正文。

## 3. 与现有机制的关系

- 已有 `read-only` 形态：子代理只读 gate（`Registry.ReadOnlyView`）。主代理的 read-only 档在
  注册工具时用同一视图（保留 todo/ask_user 等会话内工具）。
- `workspace`：现状行为（工作区内的写不审批；风险命令与受保护文件走权限服务）。
  工作区外的写审批由 `guard`/`confirmer` 继续承担，本阶段不新增路径白名单逻辑。
- `full`：工作区外写仍经 guard 保护受保护文件，但普通路径不再因「出了工作区」而审批。
- `auto`：只影响权限服务的「等待人」请求；锁、预算、死循环、secretscan、Channel 只读、
  灾难命令全部不变。
- `locks.yaml` / `config:budget` 的保护在 `evolve` 层，与本阶段无交集。

## 4. 测试清单

- 四档模式表驱动：读工具、工作区内写、工作区外写、风险命令、灾难命令、ask_user、
  plan_approval 的结果。
- auto 下锁定项仍拒绝（复用 evolve 现有测试路径 + auto 场景）。
- auto 下 Channel 写仍被拒，写 `permission_blocked`。
- 灾难集合：静态例 + 动态命令（`$X`、`$(...)`）fail-closed。
- `--mode` 优先于配置；`--yolo` 等价 auto；`/mode` 切换写 decisions 事件；
  低权限 → auto 需要确认。
- serve `GET /api/perm/mode` 返回当前模式；SSE 推 `mode_changed`。
