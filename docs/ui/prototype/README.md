# OwlTide Web UI 原型

纯前端、可交互的 OwlTide Web UI 原型。原生 HTML/CSS/JS，没有构建步骤、没有 npm 依赖、不连任何 CDN。双击 `index.html`（file://）就能用，放到任意静态服务器下也一样。以后由 `owltide serve` 用 go:embed 提供，只监听 127.0.0.1，经 SSH 隧道访问。

界面只从**事件流**渲染。现在的数据来自 `mock.js` 回放的脚本化会话；接后端时换成 `app.js` 里的 `HttpSource`（SSE + fetch），渲染代码不用改。

## 文件

| 文件 | 作用 |
|---|---|
| `index.html` | 页面骨架（侧栏、顶栏、会话流、任务栏、输入框、浮层根节点） |
| `style.css` | M3 Expressive 样式：深色/浅色两套青色种子 token、分段列表、卡片、面板、手机布局、减少动态效果 |
| `app.js` | 状态归约（事件 → 状态）、渲染、交互、命令面板、数据源抽象。开头的 `ICONS` / `SHAPES` 由脚本生成 |
| `mock.js` | 模拟事件源：几段脚本化会话 + 对用户输入的固定回复 |
| `fonts.css` | 内嵌字体（base64 woff）：Material Symbols Rounded 子集（只含用到的图标）+ Roboto Flex 拉丁子集 |
| `tools/build_fonts.py` | 扫描 app.js / index.html 用到的图标名，重新生成 `fonts.css` 和 `app.js` 里的 `ICONS`、`SHAPES` |
| `tools/shoot.sh` | 用 headless Chrome 截图：`tools/shoot.sh 名字 'demo=ask&theme=dark' 1440 900` |
| `tools/e2e.mjs` | 端到端冒烟（Node 22 + CDP），把主要流程点一遍并检查控制台 |
| `shots/` | 截图（`d-` 深色桌面，`l-` 浅色桌面，`p-` 深色手机，`lp-` 浅色手机） |

改了图标后运行：`python3 tools/build_fonts.py`（需要 fontTools；字体源在上一级 `fonts/`）。图标一律用码点渲染，不依赖连字。中文用系统字体（Noto Sans SC / PingFang SC / Microsoft YaHei）。

## 已实现的界面

- **侧栏**：品牌、新会话 FAB、搜索过滤、按「今天 / 更早」分组的会话（运行中圆点、等你处理、出错、完成时间）、用户 chip「符跃」+ 设置入口。
- **会话视图（唯一的显示模式，DSH 式 classic）**：运行中每一步是一行（图标 · 动词 · 目标 · +N -N / hits / exit / 耗时），可展开：`run_shell` 显示命令和输出，`edit`/`write_file` 显示带颜色的 unified diff，`read` 显示路径和行范围，`grep` 显示模式和命中，`web_fetch` 只显示主机名。子代理是紧凑卡片（形状头像、可写/只读、波浪进度、最近 3 个子步骤、耗时、token）。一轮结束后，过程折叠成「已完成 · N 步 · 1 分 48 秒 ›」，只留最终回复；出错的轮次保留最后一条错误。
- **ask_user 卡片**：tertiary container，M3E 连接按钮组 + 「补充说明」文本框 + 确定；轮到提问时，直接在输入框里打字发送也算回答。
- **权限申请卡片**：「申请升级到 完全权限」，仅本次 / 本会话 / 拒绝。
- **计划卡片**：编号步骤、批准并执行 / 修改（「修改」把「修改计划：」放进输入框，发出后出第 2 版计划，旧计划变灰）；执行时逐步打勾。
- **顶栏**：标题、锁定的预设 chip、「子代理树」右侧面板（按轮次分组，角色、状态、耗时、token；点击筛选会话流里该代理的步骤）、更多菜单（重命名、导出事件 JSON、后台作业、删除）。
- **任务栏**：目标行（暂停/编辑）、todo 计数（进行中/待处理/等你，全完成时显示「N 项全部完成」）、后台作业（ID、命令、计时、完成/失败/已终止、终止按钮，点击打开底部面板看末尾输出，注明服务端 1 MiB 环形缓冲）；可折叠，手机默认折叠。
- **输入框**：自动增高；`/` 命令面板（/plan /compact /model /clear /jobs）；`@` 提及文件和子代理；权限 chip（随时切，切到完全权限要确认）、计划模式 chip、模型 chip（nemotron-3.5-lightning 默认 / super-vl）；发送 / 停止（空输入且在运行 = 停止，会中断当前轮）。Enter 发送，Shift+Enter 换行，中文输入法组字时不发送。
- **统计行**：轮 · 步 · tok/s，tokens · 缓存命中，上下文占用环。设置里可关。
- **新会话对话框**：名称、工作区路径、预设卡片（列表，可加）、权限分段按钮（选完全权限会出提示）。
- **设置**：主题（跟随系统/浅色/深色）、密度（舒适/紧凑）、token 统计开关、新会话默认模型/预设/权限、API key 说明（只在服务器 `~/.config/owltide/env`，界面不显示）、关于、「模拟断线 5 秒」。
- **其他状态**：新会话空状态（带建议）、错误行（`model_error` / `router_violation`，终止性错误用实心错误容器）、「连接中断，正在重连…」横幅、上下文压缩/清空提示行。
- **响应式**：1440 桌面；≤760px 时侧栏变抽屉（带遮罩），顶栏紧凑（chip 只留图标），子代理树变底部面板，输入框贴底。
- 主题默认跟随 `prefers-color-scheme`；`prefers-reduced-motion` 时关闭全部动画（波浪、转圈、光标）。没有大面积模糊。

## 演示状态（截图用）

地址后加 `#demo=<状态>`，模拟数据会快进到那个点并冻结时间，截图可复现。可以再加 `&theme=dark|light`。

| 状态 | 内容 |
|---|---|
| `running` | 会话 A 第 2 轮进行中：两个子代理（波浪进度）、后台作业、展开的命令输出 |
| `ask` | 第 1 轮已折叠 + 第 2 轮停在 ask_user |
| `perm` | 停在「申请升级到 完全权限」 |
| `done` / `doneopen` | 第 2 轮完成并折叠 / 展开折叠 |
| `plan` / `plandone` | 会话 B（单代理、只读、计划模式）的计划卡 / 执行完 |
| `new` `settings` `tree` `job` `palette` `mention` `permmenu` `danger` | 对应的对话框、面板、菜单 |
| `empty` | 新建的空会话 |
| `error` | 会话 C 的错误行 + 断线横幅 |
| `drawer` | 手机抽屉（配合 390 宽） |

不带 `#demo` 时是实时模式：会话 A 的第 2 轮从头开始播放（长等待压缩到 2.5 秒以内），可以一路点到底。

## 模拟数据（mock.js）

- 会话 A「修复 secretscan 误报」（路由预设）：第 1 轮已完成（补 WORKLOG）；第 2 轮跑扫描（2 hits）→ general 改 `core/tool/jobctl_test.go`、explore 查同类夹具 → 后台 `go test -race ./...` → ask_user（要不要一起改 `core/model/client_test.go`）→ review 复核 → 重扫 0 hits → 提交 → `git push` 需要申请完全权限 → 最终回复。
- 会话 B「P2b M0 设计说明」（单代理、只读、计划模式）：计划卡；批准后第 1 步写文件会申请「工作区可写」。
- 会话 C「M3 router 冒烟」：`router_violation`、可重试的 `model_error`（429）、以及以上下文超窗结束的出错轮次。
- 另有 4 个已完成的简单会话。
- 你自己发的消息会得到固定回复。消息里带这些词会触发额外流程：「测试」→ 后台作业（最后失败）、「问我」→ ask_user、「推送」/「权限」→ 权限申请、「子代理」→ 派一个 explore。
- 内容只用通用描述：没有真实端点、密钥、IP 或模型服务商名；Go 模块路径用的是占位的 `github.com/owltide/owltide`。

## 事件 schema

所有事件是一个 JSON 对象，字段 snake_case。公共字段：

| 字段 | 说明 |
|---|---|
| `type` | 事件类型（下表） |
| `session_id` | 会话 ID |
| `seq` | 会话内单调递增的序号，用于断线续传（`?since=`，或 SSE 的 `Last-Event-ID`） |
| `ts` | Unix 毫秒时间戳 |
| `turn_id` | 所属轮次（轮次内的事件必有） |
| `agent_id` | 产生事件的代理；主代理是 `"main"` |

| type | 其他字段 |
|---|---|
| `session.created` | `title` `preset`(router\|single\|minimal) `permission`(read-only\|workspace-write\|danger-full-access) `model` `workspace` `plan_mode` `created_ts` |
| `session.updated` | 任意可变字段：`title` `permission` `model` `plan_mode` |
| `session.deleted` | — |
| `turn.started` | `input:{text}` `plan_mode` |
| `message.delta` | `message_id` `text`（增量） |
| `message.done` | `message_id` `final`（true = 这一轮的最终回复，折叠后仍显示） `interrupted?` `text?`（可选全文） |
| `tool.started` | `tool_call_id` `tool` `args`（run_shell:`command`；edit/write_file:`path`；read:`path` `start_line` `end_line`；grep:`pattern` `glob`；web_fetch:`url`） |
| `tool.output` | `tool_call_id` `chunk` |
| `tool.finished` | `tool_call_id` `status`(ok\|error\|denied\|interrupted) `duration_ms` `result:{exit_code? added? removed? diff? hits? lines?}` |
| `agent.spawned` | `agent_id` `parent_id` `role`(general\|explore\|review\|plan) `mode`(write\|read) `task` |
| `agent.progress` | `agent_id` `progress`(0–1) `step:{id,text,status:running\|done\|failed}` `tokens` |
| `agent.finished` | `agent_id` `status`(done\|failed\|interrupted\|budget_exhausted) `summary` `tokens` |
| `ask_user.requested` | `ask_id` `question` `options:[{id,label}]` `default_option?` `allow_text` |
| `ask_user.answered` | `ask_id` `option_id`(可为 null) `text` |
| `permission.requested` | `request_id` `tool` `current` `requested` `reason` `command?` |
| `permission.granted` | `request_id` `scope`(once\|session) |
| `permission.denied` | `request_id` |
| `plan.proposed` | `plan_id` `title` `steps:[{id,text}]` `revision` |
| `plan.approved` / `plan.rejected` | `plan_id`（rejected 带 `feedback`） |
| `plan.step_updated` | `plan_id` `step_id` `status`(running\|done\|failed) |
| `job.started` | `job_id` `command` |
| `job.output` | `job_id` `chunk`（服务端保留最近 1 MiB 环形缓冲；界面只留末尾 16 KB） |
| `job.finished` | `job_id` `status`(done\|failed\|killed) `exit_code` `duration_ms` |
| `todo.updated` | `todos:[{id,text,status:in_progress\|pending\|waiting_user\|done}]`（整表替换） |
| `goal.updated` | `goal?` `status?`(running\|paused) |
| `context.compacted` | `before_tokens` `after_tokens` |
| `context.cleared` | — |
| `turn.finished` | `status`(done\|interrupted\|error) `steps` `duration_ms` |
| `stats.updated` | `turns` `steps` `tok_per_s` `tokens_total` `cache_hit`(%) `context_used` `context_window` |
| `error` | `code`(model_error\|router_violation\|…) `message` `retry_in_ms?` |

连接状态（open / reconnecting）不是事件，由数据源回调给出。

## 后端接口（UI 期望的）

数据源抽象见 `app.js` 的 `HttpSource`：`connect(onEvent, onStatus)`、`command(name, payload)`、`now()`。地址加 `?source=http`（可选 `&base=`）就会改用它。

只读（M 阶段先做这些就能看）：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/sessions` | 会话列表：`[{id,title,preset,permission,model,workspace,plan_mode,updated_ts}]` |
| GET | `/api/sessions/:id/events?since=<seq>` | SSE，`data:` 为上面的事件 JSON；`id:` 用 `seq`，支持 `Last-Event-ID` 续传 |
| GET | `/api/sessions/:id` | （可选）会话元数据 |
| GET | `/api/sessions/:id/jobs/:job_id/output` | （可选）作业完整末尾输出 |

写入（**未实现，待后端**）：

| 方法 | 路径 | 对应 command |
|---|---|---|
| POST | `/api/sessions` | `create_session` {title, workspace, preset, permission, model} |
| POST | `/api/sessions/:id/messages` | `send_message` {text, plan_mode} |
| POST | `/api/sessions/:id/interrupt` | `interrupt` |
| POST | `/api/sessions/:id/ask/:ask_id` | `answer_ask` {option_id, text} |
| POST | `/api/sessions/:id/permissions/:request_id` | `decide_permission` {decision: once\|session\|deny} |
| POST | `/api/sessions/:id/plans/:plan_id/approve` | `approve_plan` |
| POST | `/api/sessions/:id/jobs/:job_id/kill` | `kill_job` |
| POST | `/api/sessions/:id/settings` | `set_permission` / `set_model` / `set_plan_mode` / `rename_session` |
| POST | `/api/sessions/:id/goal` | `set_goal` {goal?, status?} |
| POST | `/api/sessions/:id/compact`、`/clear` | `compact` / `clear` |
| DELETE | `/api/sessions/:id` | `delete_session` |

写入端点建议带 CSRF 防护（比如要求自定义请求头 `X-OwlTide: 1` 并校验 `Origin`），因为隧道后面是 127.0.0.1，浏览器里别的页面也能打到它。

## 验证

- `node --check app.js mock.js` 通过。
- `node tools/e2e.mjs`：实时模式下从头点到尾（ask_user 选项 + 补充说明、权限仅本次、折叠/展开、工具行展开、发消息/输入框回答提问/中断、作业面板、子代理筛选、/compact、切完全权限确认、计划批准 + 本会话授权、新会话、重命名、删除、主题、断线横幅），全部通过，控制台无错误和警告。
- 截图在 `shots/`，逐张看过：没有重叠、溢出或截断。

## 已知不足

- 只在 Chromium（headless 157）上验证过；没在真的 Supermium 144 / Win7 上跑。用到了 `color-mix()`（Chromium 111+），144 没问题。
- Markdown 只支持段落、换行、`code` 和 **粗体**；没有列表、代码块和链接。
- 会话流每次事件会重新生成受影响条目的 HTML（按条目比对字符串，只替换变了的节点）。几百步的长会话没做虚拟滚动。
- 「本会话」授权只在 mock 里记住，没有界面能撤销（除了改权限 chip）。
- 子代理的子代理（嵌套）数据模型支持，卡片只显示一层「子项」；mock 里没有嵌套的例子。
- `@` 提及的文件列表是写死的；真实版本需要一个文件搜索接口。
- 导出只导出当前已加载的事件。
- 没有把 deepseek-harness 的 apps/web 拿来对照（任务说可以看，时间上省掉了），结构按 brief 和你现有的 mockup 做。

## 决定与待你拍板的问题

已按 brief 做的决定：

1. 只有一种显示模式（classic），删掉了 mockup 里的「经典 / 对话」切换。
2. 预设创建后锁定，顶栏 chip 带锁；权限 chip 在输入框旁，随时可切，只影响之后的工具调用；完全权限要二次确认。
3. 计划模式是会话内状态（chip 或 /plan），不是预设。
4. 子代理自己的工具调用也作为行显示在会话流里，右边带角色小标签；想只看某个子代理就点它的卡片或子代理树。
5. 折叠后保留：最终回复 + （出错的轮次）最后一条错误。中间的 ask_user / 权限 / 计划卡片都进折叠。

待你决定：

1. 运行中的轮次里，主代理的中间说明（比如「先跑一遍扫描」）要不要也算「步」？现在「N 步」= 工具调用次数。
2. 折叠后要不要额外保留**改了哪些文件**的小摘要（比如 `+3 -3 · 2 个文件`）？DSH 有类似做法。
3. 子代理卡片是每个子代理一张（现在的做法），还是像旧 mockup 那样，把同时派出的只读代理并成 general 卡片下面的「子项」？
4. 权限申请的「本会话」是否需要在界面上能看到、能撤销（比如权限 chip 旁加个小标记）？
5. ask_user 进行中时，输入框里打字发出 = 回答问题（现在的做法），还是应该当成插话（打断/补充给模型）？
6. 写入端点的鉴权：隧道 + 127.0.0.1 是否足够，还是要再加一次性 token（`owltide serve` 启动时打印）？
7. 手机上任务栏默认折叠、只显示计数；要不要在有「等你」的时候自动展开？
8. 设置里「密度」和「token 统计」只存在浏览器 localStorage；要不要改成存服务器（跨设备一致）？
