/* OwlTide Web UI 原型 · 模拟事件源
 * 按 README 里的事件 schema 回放几段脚本化会话，并对用户输入给出固定的回复流程。
 * 真实后端接入时由 app.js 里的 HttpSource 取代；这里的接口和它一致：
 *   connect(onEvent, onStatus)  command(name, payload) -> Promise  now()
 * 内容只用通用描述：没有真实端点、密钥、IP 或模型服务商名。
 */
(function () {
  'use strict';

  // 演示用固定起点：2026-11-09 21:58（北京时间）
  const DEMO_FIXED = Date.UTC(2026, 10, 9, 13, 58, 0);
  const MIN = 60000;

  class Interrupt extends Error {}

  function MockSource(opts) {
    opts = opts || {};
    const target = opts.demo || null;       // 演示目标标记，到达后冻结
    let onEvent = () => {}, onStatus = () => {};
    let frozenNow = null;
    let reached = !target;
    const DEMO_T0 = target ? DEMO_FIXED : Date.now() - 2000;  // 实时模式下以当前时间为基准
    const seqs = {};
    const runs = {};    // session_id -> {abort, gates, open}
    const jobs = {};    // job_id -> {killed}
    const sessState = {}; // session_id -> {permission, plan_mode, stats, todos}
    let idn = 100;
    const nid = (p) => p + '_' + (++idn).toString(36);

    function now() { return frozenNow != null ? frozenNow : (target ? DEMO_T0 + 30 * MIN : Date.now()); }

    // ---------- 每个脚本自己的“时钟” ----------
    function Ctx(sid, t0, marks) {
      this.sid = sid;
      this.t = t0;                    // 演示/快进时的虚拟时间
      this.marks = marks || [];
      this.ff = !!target;  // 快进：sleep 立即返回；直到用户回应本脚本的 gate 或到达目标标记
      this.auto = !!target && this.marks.includes(target);  // 快进时 gate 自动用默认答案
      this.turn = null;
      this.waiters = [];
    }
    Ctx.prototype._notify = function () {
      const t = this.t;
      this.waiters = this.waiters.filter(w => { if (w.at <= t) { w.r(); return false; } return true; });
    };
    Ctx.prototype.ts = function () { return this.ff || target ? this.t : Date.now(); };
    Ctx.prototype.emit = function (type, body) {
      const ev = Object.assign({ type, session_id: this.sid, ts: this.ts() }, body || {});
      if (this.turn && ev.turn_id === undefined && type !== 'session.created' && !type.startsWith('job.') && !type.startsWith('stats') && !type.startsWith('todo') && !type.startsWith('goal')) ev.turn_id = this.turn;
      emitRaw(ev);
      return ev;
    };
    Ctx.prototype.sleep = function (ms) {
      const run = runs[this.sid];
      if (run && run.abort) return Promise.reject(new Interrupt());
      this.t += ms;
      this._notify();
      if (this.ff) return Promise.resolve();
      if (!target) ms = Math.min(ms, 2500);  // 实时模式压缩长等待，方便点着玩
      return new Promise((res, rej) => {
        const h = setTimeout(() => { if (run) { run.timers.delete(h); run.sleepers.delete(rej); } (run && run.abort) ? rej(new Interrupt()) : res(); }, ms);
        if (run) { run.timers.add(h); run.sleepers.add(rej); }
      });
    };
    Ctx.prototype.gate = function (name, dflt) {
      const run = runs[this.sid] || (runs[this.sid] = newRun());
      if (this.ff && this.auto && dflt !== undefined) return Promise.resolve(dflt);
      const self = this;
      return new Promise((res, rej) => { run.gates[name] = { res: (v) => { self.ff = false; res(v); }, rej }; });
    };
    Ctx.prototype.mark = function (name) {
      if (target && name === target && !reached) {
        reached = true;
        frozenNow = this.t;
        this.ff = false;
        return this.gate('__hold');  // 停在这里供截图；中断可以打断
      }
      return Promise.resolve();
    };

    function newRun() { return { abort: false, gates: {}, timers: new Set(), sleepers: new Set(), open: { tools: new Set(), agents: new Set(), msgs: {} } }; }

    function emitRaw(ev) {
      seqs[ev.session_id] = (seqs[ev.session_id] || 0) + 1;
      ev.seq = seqs[ev.session_id];
      onEvent(ev);
    }

    // ---------- 常用片段 ----------
    function st(sid) {
      return sessState[sid] || (sessState[sid] = { permission: 'workspace-write', plan_mode: false, stats: { turns: 0, steps: 0, tok_per_s: 0, tokens_total: 0, cache_hit: 0, context_used: 0, context_window: 131072 } });
    }
    function stats(c, d) {
      const s = st(c.sid).stats;
      s.steps += d.steps || 0; s.turns += d.turns || 0; s.tokens_total += d.tokens || 0;
      if (d.tok_per_s) s.tok_per_s = d.tok_per_s;
      if (d.cache_hit != null) s.cache_hit = d.cache_hit; else if (s.turns > 1) s.cache_hit = Math.min(93, 78 + s.turns * 3); else s.cache_hit = 64;
      if (d.context_used != null) s.context_used = d.context_used; else s.context_used = Math.min(s.context_window, s.context_used + Math.round((d.tokens || 0) * 0.35));
      c.emit('stats.updated', Object.assign({}, s));
    }
    async function say(c, text, final, agent) {
      const id = nid('m');
      const run = runs[c.sid];
      if (run) run.open.msgs[id] = '';
      if (c.ff) {
        c.emit('message.delta', { message_id: id, agent_id: agent || 'main', text });
      } else {
        const n = Math.max(6, Math.ceil(text.length / 28));
        for (let i = 0; i < text.length; i += n) {
          const chunk = text.slice(i, i + n);
          c.emit('message.delta', { message_id: id, agent_id: agent || 'main', text: chunk });
          if (run) run.open.msgs[id] += chunk;
          await c.sleep(45);
        }
      }
      if (run) delete run.open.msgs[id];
      c.emit('message.done', { message_id: id, agent_id: agent || 'main', final: !!final });
      stats(c, { tokens: text.length * 3 + 400, tok_per_s: 52 + (text.length % 13) });
    }
    async function tool(c, toolName, args, res, opt) {
      opt = opt || {};
      const id = nid('tc');
      const run = runs[c.sid];
      c.emit('tool.started', { tool_call_id: id, tool: toolName, agent_id: opt.agent || 'main', args });
      if (run) run.open.tools.add(id);
      const dur = opt.dur || 600;
      if (res.output) {
        const lines = res.output.split('\n');
        const per = Math.max(1, Math.ceil(lines.length / 4));
        for (let i = 0; i < lines.length; i += per) {
          await c.sleep(dur / Math.ceil(lines.length / per));
          c.emit('tool.output', { tool_call_id: id, chunk: lines.slice(i, i + per).join('\n') + '\n' });
        }
      } else await c.sleep(dur);
      if (run) run.open.tools.delete(id);
      const r = Object.assign({}, res); delete r.output; delete r.status;
      c.emit('tool.finished', { tool_call_id: id, status: res.status || 'ok', duration_ms: dur, result: r });
      stats(c, { steps: 1, tokens: 900 + (dur % 700) });
      return id;
    }
    function spawn(c, agent_id, role, task, parent) {
      const run = runs[c.sid]; if (run) run.open.agents.add(agent_id);
      c.emit('agent.spawned', { agent_id, parent_id: parent || 'main', role, mode: (role === 'general' || role === 'main') ? 'write' : 'read', task });
    }
    function prog(c, agent_id, progress, step, tokens) {
      c.emit('agent.progress', { agent_id, progress, step, tokens });
    }
    function finish(c, agent_id, status, summary, tokens) {
      const run = runs[c.sid]; if (run) run.open.agents.delete(agent_id);
      c.emit('agent.finished', { agent_id, status, summary, tokens });
    }
    function startJob(c, job_id, command, lines, every, failAt) {
      jobs[job_id] = { killed: false };
      const jc = new Ctx(c.sid, c.t, c.marks); jc.ff = c.ff; jc.parent = c.ff ? c : null;
      jc.emit('job.started', { job_id, command, agent_id: 'main', turn_id: c.turn });
      (async () => {
        const t0 = jc.t;
        for (let i = 0; i < lines.length; i++) {
          if (jobs[job_id].killed) return;
          await jsleep(jc, every);
          if (jobs[job_id].killed) return;
          jc.emit('job.output', { job_id, chunk: lines[i] + '\n' });
        }
        if (jobs[job_id].killed) return;
        jc.emit('job.finished', { job_id, status: failAt ? 'failed' : 'done', exit_code: failAt ? 1 : 0, duration_ms: jc.t - t0 });
      })();
    }
    // 快进时作业跟着父脚本的虚拟时钟走（父脚本停在提问/截图点时作业也停）；实时则用真定时器
    function jsleep(jc, ms) {
      jc.t += ms;
      if (!jc.parent) return new Promise(r => setTimeout(r, target ? ms : Math.min(ms, 2500)));
      const p = jc.parent;
      return new Promise(r => { p.waiters.push({ at: jc.t, r }); p._notify(); });
    }

    function todos(c, list, goal) {
      if (goal) c.emit('goal.updated', { goal: goal.text, status: goal.status || 'running' });
      c.emit('todo.updated', { todos: list.map((t, i) => ({ id: 'td' + i, text: t[1], status: t[0] })) });
    }

    async function turnWrap(c, text, body, extra) {
      const turn_id = nid('t');
      c.turn = turn_id;
      runs[c.sid] = Object.assign(runs[c.sid] || newRun(), { abort: false, gates: {}, open: { tools: new Set(), agents: new Set(), msgs: {} }, timers: new Set(), sleepers: new Set() });
      const t0 = c.ts();
      let steps0 = st(c.sid).stats.steps;
      c.emit('turn.started', Object.assign({ turn_id, input: { text }, plan_mode: !!st(c.sid).plan_mode }, extra || {}));
      stats(c, { turns: 1, tokens: 1200 });
      let status = 'done';
      try { await body(c); }
      catch (e) {
        if (!(e instanceof Interrupt)) { console.error(e); status = 'error'; c.emit('error', { code: 'mock_error', message: String(e) }); }
        else {
          status = 'interrupted';
          const run = runs[c.sid];
          c.t += 1;
          Object.keys(run.open.msgs).forEach(id => c.emit('message.done', { message_id: id, agent_id: 'main', final: false, interrupted: true }));
          run.open.tools.forEach(id => c.emit('tool.finished', { tool_call_id: id, status: 'interrupted', duration_ms: 0, result: {} }));
          run.open.agents.forEach(id => c.emit('agent.finished', { agent_id: id, status: 'interrupted', summary: '被用户中断' }));
        }
      }
      if (c._status) { status = c._status; c._status = null; }
      c.emit('turn.finished', { turn_id, status, steps: st(c.sid).stats.steps - steps0, duration_ms: c.ts() - t0 });
      c.turn = null;
      const run = runs[c.sid]; if (run) run.abort = false;
    }

    function created(c, meta) {
      const s = st(c.sid);
      s.permission = meta.permission; s.plan_mode = !!meta.plan_mode;
      c.emit('session.created', Object.assign({ created_ts: c.t, model: 'nemotron-3.5-lightning', workspace: '~/code/owltide' }, meta));
    }

    // ---------- 已完成的简单会话 ----------
    async function simple(sid, t0, meta, user, steps, final) {
      const c = new Ctx(sid, t0, []); c.ff = true;
      created(c, meta);
      await c.sleep(20000);
      await turnWrap(c, user, async (c) => {
        await c.sleep(1500);
        for (const s of steps) { await c.sleep(2400); await tool(c, s[0], s[1], s[2], { dur: s[3] || 1200 }); }
        await c.sleep(3000);
        await say(c, final, true);
      });
      c.ff = false;
    }

    // ---------- 会话 A：修复 secretscan 误报（路由预设，主演示） ----------
    async function sessionA() {
      const sid = 's_secret';
      const c = new Ctx(sid, DEMO_T0 - 12 * MIN, ['running', 'ask', 'perm', 'done']);
      const live = !target;
      c.ff = true;
      created(c, { title: '修复 secretscan 误报', preset: 'router', permission: 'workspace-write' });
      // 第 1 轮（历史，已完成）
      await c.sleep(40000);
      startJob(c, 'job_1', 'go vet ./...', ['# 无输出'], 9000);
      await turnWrap(c, '先把 M4 的 WORKLOG 补上，哈希等推送后再替换', async (c) => {
        await c.sleep(2000);
        await tool(c, 'read', { path: 'WORKLOG.md', start_line: 1, end_line: 120 }, { lines: 120 }, { dur: 300 });
        await c.sleep(9000);
        spawn(c, 'a_w1', 'general', '在 WORKLOG.md 末尾加 M4 条目');
        prog(c, 'a_w1', .5, { id: 's1', text: '编辑 WORKLOG.md', status: 'running' }, 2100);
        await tool(c, 'edit', { path: 'WORKLOG.md' }, { added: 18, removed: 0, diff: '@@ -212,0 +213,18 @@\n+## M4 · 后台作业（2026-11-09）\n+- run_shell background → job_output / job_kill\n+- worker 角色并入 general\n+- 提交：<待推送后替换>' }, { agent: 'a_w1', dur: 900 });
        await c.sleep(21000);
        finish(c, 'a_w1', 'done', 'M4 条目已写入', 3400);
        await c.sleep(14000);
        await tool(c, 'run_shell', { command: 'git add WORKLOG.md && git commit -m "docs: WORKLOG 补 M4"' }, { exit_code: 0, output: '[main 3c1d0aa] docs: WORKLOG 补 M4\n 1 file changed, 18 insertions(+)' }, { dur: 800 });
        await c.sleep(30000);
        await tool(c, 'run_shell', { command: 'git log --oneline -1 origin/main' }, { exit_code: 0, output: '91243e9 jobctl: background jobs via run_shell' }, { dur: 400 });
        await tool(c, 'edit', { path: 'WORKLOG.md' }, { added: 1, removed: 1, diff: '@@ -217,1 +217,1 @@\n-- 提交：<待推送后替换>\n+- 提交：91243e9' }, { dur: 500 });
        await tool(c, 'run_shell', { command: 'go vet ./...' }, { exit_code: 0, output: '' }, { dur: 2800 });
        await c.sleep(40000);
        await say(c, 'WORKLOG 已加上 M4 条目并单独提交，占位哈希换成了 `91243e9`。`go vet ./...` 无输出。', true);
      });
      // 第 2 轮（实时演示）
      c.t = DEMO_T0;
      c.ff = !!target;
      if (live) { c.ff = false; await c.sleep(1200); }
      await turnA2(c);
    }

    async function turnA2(c) {
      await turnWrap(c, 'pre-push 拦了，看看 secretscan 这两处是不是误报，是就修掉', async (c) => {
        todos(c, [['in_progress', '确认 2 处命中是否误报'], ['pending', '把假 token 换成占位符'], ['pending', '复核并重跑扫描'], ['pending', '推送']], { text: '修掉 secretscan 误报并重新推送' });
        await c.sleep(900);
        await say(c, '先跑一遍扫描，看命中位置。');
        await tool(c, 'run_shell', { command: 'scripts/secretscan origin/main..HEAD' }, { exit_code: 1, hits: 2, status: 'error', output: '$ scripts/secretscan origin/main..HEAD\ncore/tool/jobctl_test.go:41  rule=generic-token  sha256=3f9a0c…\ncore/tool/jobctl_test.go:58  rule=generic-token  sha256=b27c41…\n2 hits · exit 1' }, { dur: 1400 });
        await tool(c, 'read', { path: 'core/tool/jobctl_test.go', start_line: 30, end_line: 70 }, { lines: 41 }, { dur: 300 });
        await c.sleep(600);
        await say(c, '两处都是测试里手写的假 token，不在白名单里，所以被当成了 key。我让 general 把它们换成明显的占位符，explore 去查别的包有没有同类写法。顺手在后台跑一遍 `go test -race`。');
        todos(c, [['done', '确认 2 处命中是否误报'], ['in_progress', '把假 token 换成占位符'], ['pending', '复核并重跑扫描'], ['pending', '推送']]);
        startJob(c, 'job_2', 'go test -race ./...', [
          'ok  \tgithub.com/owltide/owltide/core/config\t1.92s',
          'ok  \tgithub.com/owltide/owltide/core/gitstore\t4.37s',
          'ok  \tgithub.com/owltide/owltide/core/sessionlog\t0.88s',
          'ok  \tgithub.com/owltide/owltide/core/agent\t6.12s',
          'ok  \tgithub.com/owltide/owltide/core/model\t1.05s',
          'ok  \tgithub.com/owltide/owltide/core/tool\t9.48s',
          'ok  \tgithub.com/owltide/owltide/cmd/owltide\t2.30s'], 9000);
        spawn(c, 'a_gen', 'general', '把 jobctl_test.go 里的假 token 换成占位符');
        spawn(c, 'a_exp', 'explore', '查其他包有没有同类测试夹具');
        await c.sleep(500);
        prog(c, 'a_gen', .15, { id: 'g1', text: '读取 core/tool/jobctl_test.go', status: 'running' }, 800);
        prog(c, 'a_exp', .2, { id: 'e1', text: '搜索 *_test.go 中的 token 字面量', status: 'running' }, 600);
        await tool(c, 'grep', { pattern: 'tok_[A-Za-z0-9]{8,}', glob: '**/*_test.go' }, { hits: 3, output: 'core/tool/jobctl_test.go:41\ncore/tool/jobctl_test.go:58\ncore/model/client_test.go:22' }, { agent: 'a_exp', dur: 900 });
        prog(c, 'a_gen', .35, { id: 'g1', text: '读取 core/tool/jobctl_test.go', status: 'done' }, 1500);
        prog(c, 'a_gen', .45, { id: 'g2', text: '替换 2 处夹具为 FAKE_TOKEN_FOR_TEST', status: 'running' }, 1900);
        prog(c, 'a_exp', .6, { id: 'e1', text: '搜索 *_test.go 中的 token 字面量', status: 'done' }, 1300);
        prog(c, 'a_exp', .7, { id: 'e2', text: '读取 core/model/client_test.go', status: 'running' }, 1500);
        await c.sleep(36000);
        await c.mark('running');
        await tool(c, 'read', { path: 'core/model/client_test.go', start_line: 15, end_line: 30 }, { lines: 16 }, { agent: 'a_exp', dur: 400 });
        const editPerm = await needPerm(c, 'workspace-write', 'edit', '修改 core/tool/jobctl_test.go 需要写入工作区', 'edit core/tool/jobctl_test.go');
        if (editPerm) await tool(c, 'edit', { path: 'core/tool/jobctl_test.go' }, { added: 2, removed: 2, diff: '@@ -41,1 +41,1 @@\n-\ttoken := "tok_9fK2…"\n+\ttoken := "FAKE_TOKEN_FOR_TEST"\n@@ -58,1 +58,1 @@\n-\twant := "tok_9fK2…"\n+\twant := "FAKE_TOKEN_FOR_TEST"' }, { agent: 'a_gen', dur: 700 });
        prog(c, 'a_gen', .6, { id: 'g2', text: '替换 2 处夹具为 FAKE_TOKEN_FOR_TEST', status: editPerm ? 'done' : 'failed' }, 2600);
        finish(c, 'a_exp', 'done', 'core/model/client_test.go:22 也有一处同类夹具', 2400);
        prog(c, 'a_gen', .62, { id: 'g3', text: '等待主代理确认范围', status: 'running' }, 2600);
        await c.sleep(700);
        // ask_user
        const ask_id = nid('ask');
        c.emit('ask_user.requested', { ask_id, agent_id: 'main', question: 'explore 在 `core/model/client_test.go` 里也找到 1 处同类夹具。要一起改，还是只改这次扫描命中的两处？', options: [{ id: 'all', label: '一起改' }, { id: 'two', label: '只改两处' }, { id: 'show', label: '先给我看' }], default_option: 'all', allow_text: true });
        todos(c, [['done', '确认 2 处命中是否误报'], ['in_progress', '把假 token 换成占位符'], ['waiting_user', '是否一起改 core/model 的夹具'], ['pending', '复核并重跑扫描'], ['pending', '推送']]);
        await c.mark('ask');
        let ans = await c.gate('ask', { option_id: 'all', text: '' });
        c.emit('ask_user.answered', { ask_id, option_id: ans.option_id || null, text: ans.text || '' });
        await c.sleep(500);
        if (ans.option_id === 'show') {
          await tool(c, 'read', { path: 'core/model/client_test.go', start_line: 20, end_line: 24 }, { lines: 5, output: '20  func TestClientAuthHeader(t *testing.T) {\n21  \tc := newTestClient()\n22  \tc.key = "tok_Qm81…"\n23  \tif got := c.header(); got == "" {' }, { dur: 300 });
          await say(c, '就是第 22 行这个字面量，和前两处同一个模式。我按「一起改」处理。');
          ans = { option_id: 'all' };
        }
        const both = ans.option_id !== 'two';
        todos(c, [['done', '确认 2 处命中是否误报'], ['in_progress', '把假 token 换成占位符'], ['pending', '复核并重跑扫描'], ['pending', '推送']]);
        prog(c, 'a_gen', .7, { id: 'g3', text: '等待主代理确认范围', status: 'done' }, 2800);
        if (both) {
          prog(c, 'a_gen', .75, { id: 'g4', text: '替换 core/model/client_test.go 的夹具', status: 'running' }, 3000);
          await tool(c, 'edit', { path: 'core/model/client_test.go' }, { added: 1, removed: 1, diff: '@@ -22,1 +22,1 @@\n-\tc.key = "tok_Qm81…"\n+\tc.key = "FAKE_TOKEN_FOR_TEST"' }, { agent: 'a_gen', dur: 600 });
          prog(c, 'a_gen', .82, { id: 'g4', text: '替换 core/model/client_test.go 的夹具', status: 'done' }, 3300);
        }
        prog(c, 'a_gen', .88, { id: 'g5', text: '运行 go test ./core/tool/ ./core/model/', status: 'running' }, 3400);
        await tool(c, 'run_shell', { command: 'go test ./core/tool/ ./core/model/' }, { exit_code: 0, output: 'ok  \tgithub.com/owltide/owltide/core/tool\t9.51s\nok  \tgithub.com/owltide/owltide/core/model\t1.07s' }, { agent: 'a_gen', dur: 2600 });
        prog(c, 'a_gen', 1, { id: 'g5', text: '运行 go test ./core/tool/ ./core/model/', status: 'done' }, 3700);
        finish(c, 'a_gen', 'done', both ? '3 处夹具已换成占位符，测试通过' : '2 处夹具已换成占位符，测试通过', 3900);
        todos(c, [['done', '确认 2 处命中是否误报'], ['done', '把假 token 换成占位符'], ['in_progress', '复核并重跑扫描'], ['pending', '推送']]);
        spawn(c, 'a_rev', 'review', '复核这次改动');
        prog(c, 'a_rev', .3, { id: 'r1', text: '查看 git diff', status: 'running' }, 500);
        await c.sleep(4000);
        await tool(c, 'run_shell', { command: 'git diff --stat' }, { exit_code: 0, output: ' core/tool/jobctl_test.go   | 4 ++--\n' + (both ? ' core/model/client_test.go  | 2 +-\n 2 files changed, 3 insertions(+), 3 deletions(-)' : ' 1 file changed, 2 insertions(+), 2 deletions(-)') }, { agent: 'a_rev', dur: 400 });
        await c.sleep(5000);
        prog(c, 'a_rev', 1, { id: 'r1', text: '查看 git diff', status: 'done' }, 1400);
        finish(c, 'a_rev', 'done', '只改了测试夹具，没碰业务代码；占位符不会被扫描规则命中', 1600);
        await tool(c, 'run_shell', { command: 'scripts/secretscan origin/main..HEAD' }, { exit_code: 0, hits: 0, output: '$ scripts/secretscan origin/main..HEAD\n0 hits · exit 0' }, { dur: 1300 });
        await tool(c, 'run_shell', { command: 'git commit -am "test: 用占位符替换假 token"' }, { exit_code: 0, output: '[main 7a2e5d1] test: 用占位符替换假 token\n ' + (both ? '2 files changed, 3 insertions(+), 3 deletions(-)' : '1 file changed, 2 insertions(+), 2 deletions(-)') }, { dur: 500 });
        todos(c, [['done', '确认 2 处命中是否误报'], ['done', '把假 token 换成占位符'], ['done', '复核并重跑扫描'], ['in_progress', '推送']]);
        const ok = await needPerm(c, 'danger-full-access', 'run_shell', '`git push` 需要访问网络，超出「工作区可写」的范围。', 'git push origin main', 'perm');
        let pushed = false;
        if (ok) {
          await tool(c, 'run_shell', { command: 'git push origin main' }, { exit_code: 0, output: 'pre-push: secretscan 91243e9..7a2e5d1 → 0 hits\nTo origin\n   91243e9..7a2e5d1  main -> main' }, { dur: 2100 });
          pushed = true;
          todos(c, [['done', '确认 2 处命中是否误报'], ['done', '把假 token 换成占位符'], ['done', '复核并重跑扫描'], ['done', '推送']]);
        } else {
          todos(c, [['done', '确认 2 处命中是否误报'], ['done', '把假 token 换成占位符'], ['done', '复核并重跑扫描'], ['pending', '推送（权限被拒，等你手动推）']]);
        }
        await c.sleep(800);
        await say(c, (both ? '是误报，已修好：`core/tool/jobctl_test.go` 两处和 `core/model/client_test.go` 一处手写的假 token 都换成了 `FAKE_TOKEN_FOR_TEST`。' : '是误报，已修好：`core/tool/jobctl_test.go` 两处手写的假 token 换成了 `FAKE_TOKEN_FOR_TEST`，`core/model` 那处没动。') +
          '\n\nreview 确认只动了测试夹具；重跑扫描 0 命中，相关包测试通过。' + (pushed ? '已推送 `91243e9..7a2e5d1`，pre-push 也是 0 命中。' : '推送的权限申请被拒，提交 `7a2e5d1` 还在本地，你可以手动 `git push`。') + '后台的 `go test -race` 结果见任务栏。', true);
        stats(c, { tokens: 800, cache_hit: 91 });
      });
      await c.mark('done');
    }

    const ORDER = ['read-only', 'workspace-write', 'danger-full-access'];
    async function needPerm(c, need, toolName, reason, command, markName) {
      const cur = st(c.sid).permission;
      if (ORDER.indexOf(cur) >= ORDER.indexOf(need)) return true;
      if (st(c.sid).grantSession && ORDER.indexOf(st(c.sid).grantSession) >= ORDER.indexOf(need)) return true;
      const request_id = nid('pr');
      c.emit('permission.requested', { request_id, tool: toolName, current: cur, requested: need, reason, command });
      if (markName) await c.mark(markName);
      const d = await c.gate('perm', { decision: 'once' });
      if (d.decision === 'deny') { c.emit('permission.denied', { request_id }); return false; }
      if (d.decision === 'session') st(c.sid).grantSession = need;
      c.emit('permission.granted', { request_id, scope: d.decision });
      return true;
    }

    // ---------- 会话 B：计划模式（单代理，只读） ----------
    async function sessionB() {
      const sid = 's_plan';
      const c = new Ctx(sid, DEMO_T0 - 46 * MIN, ['plan', 'plan_done']);
      c.ff = true;
      created(c, { title: 'P2b M0 设计说明', preset: 'single', permission: 'read-only', plan_mode: true });
      await c.sleep(30000);
      await turnWrap(c, '起草 P2b M0 设计说明：Goal/Plan/Todo、verifier、压缩和跨会话记忆', async (c) => {
        todos(c, [['in_progress', '读现有设计文档'], ['pending', '出计划']], { text: '写出 P2b M0 设计说明，交给主 AI 实现' });
        await c.sleep(1500);
        await tool(c, 'read', { path: 'docs/design/p2a-m0.md', start_line: 1, end_line: 240 }, { lines: 240 }, { dur: 400 });
        await tool(c, 'grep', { pattern: 'Goal|Todo|verifier', glob: 'docs/**/*.md' }, { hits: 14, output: 'docs/roadmap.md:31\ndocs/roadmap.md:44\n…' }, { dur: 500 });
        await tool(c, 'read', { path: 'core/sessionlog/log.go', start_line: 1, end_line: 96 }, { lines: 96 }, { dur: 300 });
        await planFlow(c, 'p_1', [
          '在 docs/design/p2b-m0.md 写目标与非目标：Goal/Plan/Todo 三个文件的格式和生命周期',
          'verifier：在全新上下文里按 Todo 逐条验收，失败时回写原因，不复用主会话历史',
          '压缩：会话 JSONL 仍是唯一真相，上下文只是视图；压缩产物写成 summary 事件',
          '跨会话记忆：只读注入 + 显式写入工具，写入走现有 secret gate',
          '列出 M1–M3 拆分和每步的验收命令，留出待你拍板的问题'
        ]);
      });
    }
    async function planFlow(c, plan_id, steps, revised) {
      todos(c, [['done', '读现有设计文档'], ['waiting_user', '批准计划']]);
      await say(c, revised ? '按你的意见改了计划，第 2 步换成先补测试，再写文档：' : '下面是计划。批准后我会按步执行；当前权限是「只读」，写文档时会申请升级。');
      c.emit('plan.proposed', { plan_id, title: 'P2b M0 设计说明', steps: steps.map((t, i) => ({ id: 'ps' + i, text: t })), revision: revised ? 2 : 1 });
      await c.mark('plan');
      const d = await c.gate('plan', { action: 'approve' });
      if (d.action !== 'approve') { c.emit('plan.rejected', { plan_id, feedback: d.feedback || '' }); return; }
      c.emit('plan.approved', { plan_id });
      todos(c, [['done', '读现有设计文档'], ['done', '批准计划'], ['in_progress', '按计划写文档']]);
      for (let i = 0; i < steps.length; i++) {
        c.emit('plan.step_updated', { plan_id, step_id: 'ps' + i, status: 'running' });
        if (i === 0) {
          const ok = await needPerm(c, 'workspace-write', 'write_file', '写 `docs/design/p2b-m0.md` 需要写入工作区，当前是「只读」。', 'write_file docs/design/p2b-m0.md');
          if (!ok) { c.emit('plan.step_updated', { plan_id, step_id: 'ps0', status: 'failed' }); await say(c, '没有写权限，计划停在第 1 步。你可以把权限切到「工作区可写」后让我继续。', true); return; }
          await tool(c, 'write_file', { path: 'docs/design/p2b-m0.md' }, { added: 42, removed: 0, diff: '@@ -0,0 +1,42 @@\n+# P2b M0 设计说明\n+\n+## 目标\n+- Goal / Plan / Todo 三个文件……' }, { dur: 700 });
        } else {
          await tool(c, 'edit', { path: 'docs/design/p2b-m0.md' }, { added: 20 + i * 7, removed: i % 2, diff: '@@ -' + (40 + i * 20) + ',0 +' + (40 + i * 20) + ',' + (20 + i * 7) + ' @@\n+## ' + steps[i].slice(0, 18) + '…' }, { dur: 900 });
        }
        c.emit('plan.step_updated', { plan_id, step_id: 'ps' + i, status: 'done' });
        await c.sleep(600);
      }
      todos(c, [['done', '读现有设计文档'], ['done', '批准计划'], ['done', '按计划写文档']]);
      await say(c, '设计说明写好了：`docs/design/p2b-m0.md`，共 5 节。文末列了 3 个待你决定的问题（verifier 预算、压缩触发阈值、记忆写入是否要人工确认）。', true);
      await c.mark('plan_done');
    }

    // ---------- 会话 C：带错误的冒烟测试 ----------
    async function sessionC() {
      const sid = 's_err';
      const c = new Ctx(sid, DEMO_T0 - 26 * 60 * MIN, []);
      c.ff = true;
      created(c, { title: 'M3 router 冒烟', preset: 'router', permission: 'workspace-write' });
      await c.sleep(20000);
      await turnWrap(c, '用 router 预设跑一遍冒烟：列出 core 下的包和各自的测试数', async (c) => {
        await c.sleep(1500);
        await say(c, '我直接看一下目录。');
        c.emit('error', { code: 'router_violation', agent_id: 'main', message: '主代理尝试直接调用 run_shell，已被系统层拦下（router 预设下主代理只能委派）。改为交给 explore。' });
        spawn(c, 'a_e9', 'explore', '列出 core/ 下的包和测试数');
        await tool(c, 'run_shell', { command: 'go list ./core/...' }, { exit_code: 0, output: 'github.com/owltide/owltide/core/agent\ngithub.com/owltide/owltide/core/config\ngithub.com/owltide/owltide/core/gitstore\ngithub.com/owltide/owltide/core/model\ngithub.com/owltide/owltide/core/sessionlog\ngithub.com/owltide/owltide/core/tool' }, { agent: 'a_e9', dur: 900 });
        c.emit('error', { code: 'model_error', agent_id: 'a_e9', message: '模型服务返回 429（限流），8 秒后自动重试（1/3）。', retry_in_ms: 8000 });
        await c.sleep(8000);
        await tool(c, 'grep', { pattern: '^func Test', glob: 'core/**/*_test.go' }, { hits: 187 }, { agent: 'a_e9', dur: 700 });
        finish(c, 'a_e9', 'done', '6 个包，共 187 个测试', 5200);
        await say(c, 'core 下 6 个包，共 187 个测试：agent 41、tool 52、gitstore 38、sessionlog 21、config 19、model 16。router 拦截按预期生效。', true);
      });
      await c.sleep(4 * MIN);
      await turnWrap(c, '再让 review 把 M3 的改动从头过一遍', async (c) => {
        await c.sleep(1200);
        spawn(c, 'a_r9', 'review', '复核 5f53c17 之前的 10 个提交');
        await tool(c, 'run_shell', { command: 'git log --stat 45b2760..5f53c17' }, { exit_code: 0, output: '(省略 14 个文件的 stat)' }, { agent: 'a_r9', dur: 1100 });
        await c.sleep(2000);
        finish(c, 'a_r9', 'failed', '上下文超出窗口，未完成');
        c.emit('error', { code: 'model_error', agent_id: 'a_r9', message: '请求超出模型上下文窗口（131072 tok）。建议先 /compact，或缩小复核范围后重试。' });
        c._status = 'error';
      });
    }

    // ---------- 用户输入的固定回复 ----------
    async function canned(sid, text) {
      const c = new Ctx(sid, now(), []); c.ff = false;
      const s = st(sid);
      if (s.plan_mode) {
        await turnWrap(c, text, async (c) => {
          await c.sleep(800);
          await tool(c, 'read', { path: 'docs/design/p2b-m0.md', start_line: 1, end_line: 60 }, { lines: 60 }, { dur: 300 });
          await planFlow(c, nid('p'), [
            '先为 Goal/Plan/Todo 的解析写表驱动测试（含损坏文件）',
            '在 docs/design/p2b-m0.md 写目标、非目标和文件格式',
            'verifier 在全新上下文里逐条验收 Todo',
            '压缩与跨会话记忆的边界，以及 M1–M3 拆分'
          ], true);
        });
        return;
      }
      await turnWrap(c, text, async (c) => {
        await c.sleep(700);
        await tool(c, 'grep', { pattern: text.replace(/\s+/g, ' ').slice(0, 24), glob: '**/*.go' }, { hits: (text.length * 7) % 9 }, { dur: 500 });
        if (/测试|test/i.test(text)) {
          startJob(c, nid('job'), 'go test ./...', ['ok  \tgithub.com/owltide/owltide/core/agent\t5.90s', 'ok  \tgithub.com/owltide/owltide/core/tool\t9.12s', 'FAIL\tgithub.com/owltide/owltide/core/model\t0.31s'], 2500, true);
        }
        if (/问我|ask/i.test(text)) {
          const ask_id = nid('ask');
          c.emit('ask_user.requested', { ask_id, agent_id: 'main', question: '（演示）要按哪种方式继续？', options: [{ id: 'a', label: '方案 A' }, { id: 'b', label: '方案 B' }], allow_text: true });
          const a = await c.gate('ask');
          c.emit('ask_user.answered', { ask_id, option_id: a.option_id || null, text: a.text || '' });
        }
        if (/权限|push|推送/i.test(text)) {
          const ok = await needPerm(c, 'danger-full-access', 'run_shell', '`git push` 需要访问网络。', 'git push origin main');
          if (ok) await tool(c, 'run_shell', { command: 'git push origin main' }, { exit_code: 0, output: 'Everything up-to-date' }, { dur: 900 });
        }
        if (/子代理|agent/i.test(text)) {
          spawn(c, nid('a'), 'explore', '（演示）查一下相关代码');
          await c.sleep(2500);
        }
        await say(c, '（演示数据）收到：「' + text.slice(0, 60) + '」。\n\n这是模拟回复：真实后端接入后，这里是模型的流式输出。可以试试在消息里带上「测试」「问我」「推送」「子代理」，会触发后台作业、提问、权限申请和子代理。', true);
      });
    }

    // ---------- 命令 ----------
    function command(name, p) {
      p = p || {};
      const sid = p.session_id;
      const run = runs[sid];
      const c = new Ctx(sid, now(), []); c.ff = false;
      const resolveGate = (g, v) => { if (run && run.gates[g]) { const x = run.gates[g]; delete run.gates[g]; x.res(v); return true; } return false; };
      switch (name) {
        case 'create_session': {
          const id = nid('s');
          const cc = new Ctx(id, now(), []);
          created(cc, { title: p.title || '新会话', preset: p.preset || 'router', permission: p.permission || 'workspace-write', workspace: p.workspace || '~/code/owltide' });
          return Promise.resolve({ session_id: id });
        }
        case 'send_message':
          if (run && run.gates.ask) { resolveGate('ask', { option_id: null, text: p.text }); return Promise.resolve({ ok: true, as: 'answer' }); }
          if (run && run.gates.plan && p.plan_mode) { resolveGate('plan', { action: 'revise', feedback: p.text }); setTimeout(() => canned(sid, p.text), 60); return Promise.resolve({ ok: true }); }
          canned(sid, p.text);
          return Promise.resolve({ ok: true });
        case 'interrupt':
          if (run) {
            run.abort = true;
            run.timers.forEach(clearTimeout); run.timers.clear();
            run.sleepers.forEach(rej => rej(new Interrupt())); run.sleepers.clear();
            Object.keys(run.gates).forEach(k => { const g = run.gates[k]; delete run.gates[k]; g.rej(new Interrupt()); });
          }
          return Promise.resolve({ ok: true });
        case 'answer_ask': resolveGate('ask', { option_id: p.option_id, text: p.text || '' }); return Promise.resolve({ ok: true });
        case 'decide_permission': resolveGate('perm', { decision: p.decision }); return Promise.resolve({ ok: true });
        case 'approve_plan': resolveGate('plan', { action: 'approve' }); return Promise.resolve({ ok: true });
        case 'revise_plan': return Promise.resolve({ ok: true }); // 修改走 send_message(plan_mode)
        case 'kill_job':
          if (jobs[p.job_id] && !jobs[p.job_id].killed) { jobs[p.job_id].killed = true; c.emit('job.finished', { job_id: p.job_id, status: 'killed', exit_code: -9 }); }
          return Promise.resolve({ ok: true });
        case 'set_permission': st(sid).permission = p.permission; st(sid).grantSession = null; c.emit('session.updated', { permission: p.permission }); return Promise.resolve({ ok: true });
        case 'set_model': c.emit('session.updated', { model: p.model }); return Promise.resolve({ ok: true });
        case 'set_plan_mode': st(sid).plan_mode = !!p.plan_mode; c.emit('session.updated', { plan_mode: !!p.plan_mode }); return Promise.resolve({ ok: true });
        case 'rename_session': c.emit('session.updated', { title: p.title }); return Promise.resolve({ ok: true });
        case 'delete_session': command('interrupt', p); c.emit('session.deleted', {}); return Promise.resolve({ ok: true });
        case 'set_goal': c.emit('goal.updated', p.goal != null ? { goal: p.goal, status: p.status || 'running' } : { status: p.status }); return Promise.resolve({ ok: true });
        case 'compact': {
          const s = st(sid).stats; const before = s.context_used;
          s.context_used = Math.round(before * 0.38);
          c.emit('context.compacted', { before_tokens: before, after_tokens: s.context_used });
          c.emit('stats.updated', Object.assign({}, s));
          return Promise.resolve({ ok: true });
        }
        case 'clear': { const s = st(sid).stats; s.context_used = 2100; c.emit('context.cleared', {}); c.emit('stats.updated', Object.assign({}, s)); return Promise.resolve({ ok: true }); }
      }
      return Promise.reject(new Error('unknown command ' + name));
    }

    function simulateDisconnect(ms) {
      onStatus('reconnecting');
      setTimeout(() => onStatus('open'), ms || 5000);
    }

    function connect(ev, stat) {
      onEvent = ev; onStatus = stat || onStatus;
      onStatus('open');
      const D = DEMO_T0;
      simple('s_agents', D - 3 * 60 * MIN, { title: 'AGENTS.md 起草', preset: 'single', permission: 'workspace-write' },
        '起草 AGENTS.md：给主 AI 的仓库约定和汇报格式',
        [['read', { path: 'README.md', start_line: 1, end_line: 80 }, { lines: 80 }], ['write_file', { path: 'AGENTS.md' }, { added: 64, removed: 0, diff: '@@ -0,0 +1,64 @@\n+# AGENTS.md\n+\n+## 汇报\n+- 只在停下或里程碑时汇报，附原始输出' }]],
        '`AGENTS.md` 写好了（64 行）：仓库结构、提交约定、汇报格式和推送前的扫描要求。');
      simple('s_m4', D - 5 * 60 * MIN, { title: 'M4 作业控制验收', preset: 'router', permission: 'workspace-write' },
        '验收 M4：后台作业、job_output、job_kill',
        [['run_shell', { command: 'go test ./core/tool/ -run Job -count=1' }, { exit_code: 0, output: 'ok  \tgithub.com/owltide/owltide/core/tool\t3.48s' }, 3400], ['read', { path: 'core/tool/jobctl.go', start_line: 1, end_line: 140 }, { lines: 140 }]],
        'M4 验收通过：后台作业的启动、输出环形缓冲（1 MiB）和 kill 都有测试覆盖。');
      simple('s_seslog', D - 50 * 60 * MIN, { title: 'sessionlog 断尾修复', preset: 'single', permission: 'workspace-write' },
        '恢复会话时先截掉损坏的尾行再追加',
        [['edit', { path: 'core/sessionlog/log.go' }, { added: 23, removed: 4, diff: '@@ -88,4 +88,23 @@\n-\tf.Seek(0, io.SeekEnd)\n+\tif err := RepairTornTail(f); err != nil {\n+\t\treturn nil, err\n+\t}' }], ['run_shell', { command: 'go test ./core/sessionlog/' }, { exit_code: 0, output: 'ok  \tgithub.com/owltide/owltide/core/sessionlog\t0.91s' }]],
        '已加 `RepairTornTail`：恢复前截掉不完整的最后一行，测试覆盖了断在半个 JSON 的情况。');
      simple('s_go', D - 76 * 60 * MIN, { title: 'Go 1.26.10 升级', preset: 'minimal', permission: 'workspace-write' },
        '把 Go 升到 1.26.10，go.mod 加 toolchain 行',
        [['edit', { path: 'go.mod' }, { added: 2, removed: 1, diff: '@@ -3,1 +3,2 @@\n-go 1.26.0\n+go 1.26.10\n+toolchain go1.26.10' }], ['run_shell', { command: 'govulncheck ./...' }, { exit_code: 0, output: 'No vulnerabilities found.' }, 5200]],
        '已升级到 Go 1.26.10，`govulncheck` 未发现问题。');
      const oops = (e) => { if (!(e instanceof Interrupt)) console.error(e); };
      sessionC().catch(oops);
      sessionB().catch(oops);
      sessionA().catch(oops);
    }

    return { kind: 'mock', connect, command, now, simulateDisconnect, demoTarget: target };
  }

  window.OwlMockSource = MockSource;
})();
