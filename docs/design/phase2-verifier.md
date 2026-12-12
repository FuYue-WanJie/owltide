# 阶段 2 设计：独立验收者 verifier（P2b-M4/M5，2026-12-12）

依据：`docs/design/p2b.md` §2 与总任务书 §四。

## 1. 数据结构

- 内置角色 `verifier`（`core/agents/builtin.go`，builtinVersion 5）：
  - `Readonly: true`，工具 `read_file` / `list_dir` / `run_shell`（只读 gate 与 review 同级），预算 10 轮 / 100000 token / 30s。
  - 系统提示要求独立复核：读原始材料、自己跑只读检查，绝不信任被验收者的 summary；
    输出 `verdict: <confirmed|rejected|inconclusive>` + `checks:` + `gaps:`。
- 解析：`core/subagent/verdict.go`
  - `ParseVerdict(summary)`：取第一条 `verdict:` 行，闭集匹配；`refuted` = rejected，`partial` = inconclusive（兼容 p2b 旧提示词措辞），未知词不猜。
  - `verdictRefs(refs)`：从 context_refs 提取 `plan:<id>` / `goal:<id>`。
- 持久化：`core/goalplan/verdicts.go`
  - `VerdictRecord{ts, plan, goal, verdict, sub}`，JSONL 追加。
  - `VerdictLog.Append(refs, verdict, sub)`、`LastFor(planID)`（后写覆盖先写）。

## 2. 写入位置

- 角色定义：`~/.owltide/agents/verifier.md`（SeedBuiltins 播种，哈希升级机制）。
- 审计事件：`~/.owltide/logs/subagents.jsonl`：`{event:"verified", verdict, plan|goal, sub}`（白名单字段，无 summary 正文）。
- 验收记录：`~/.owltide/logs/verdicts.jsonl`（不入 git）。
- 门槛配置：`config.yaml` 的 `verifier.require_for_done`（默认 false）。

## 3. 与现有机制的关系

- 完全复用 `agent_start → runSession → deliver` 管道，verifier 只是角色。
- **证据规则**：`agent_start` 启动 verifier 时必须有 context_refs（文件、命令输出 spill、plan/goal 文档）。
  没有 refs 直接拒绝——否则它只能拿执行者的 summary 当证据。子代理不能再生子代理（深度 1），
  verifier 永远是全新会话，不可能复用执行该 plan 的会话上下文。
- `agent_send` 对已投递会话的拒绝（M2.1 已有）同样挡住「把 verifier 会话拿去复用」。
- plan 置 done：`plan_update` 在状态迁移前查 `VerdictLog.LastFor(plan id)`：
  无 confirmed verdict 时默认在结果尾部追加软提示；`require_for_done: true` 时直接报错、状态不变。
  auto 模式不影响该门槛（与权限服务无关）。

## 4. 测试清单

- 角色形状：verifier 存在、只读、工具集正确、无写工具、提示词含 verdict 结构。
- 只读 gate：复用既有只读角色测试（ReadOnlyView）。
- 证据只接受原始来源：无 refs 拒绝，有 refs 放行，非 verifier 角色不受影响。
- verdict 解析表驱动（含别名与未知词）。
- verdict 事件形状：verified 事件带 verdict/plan/sub，不含 summary 正文；OnVerdict 收到 refs。
- 软提示 / 硬门槛 / confirmed 放行 / inconclusive 不满足硬门槛。

## 5. 偏离

- p2b §2.5 问题 4 说 verifier 允许 parallel；本实现中 parallel 没有 context_refs 通道，
  为保证「证据必须是原始来源」，parallel 启动 verifier 会被拒绝（提示改用 single）。
  需要时再给 parallel 的 tasks 元素加 refs 字段。
