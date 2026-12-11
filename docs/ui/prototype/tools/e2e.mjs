// 端到端冒烟：用 headless Chrome + CDP 点一遍主要流程（实时模拟，不用 demo 冻结）
// 用法：node tools/e2e.mjs
import { spawn } from 'node:child_process';
import { readdirSync } from 'node:fs';
import path from 'node:path';
const base = '/tmp/chrome-headless-shell';
const d1 = readdirSync(base).find(x => !x.startsWith('.')); const d2 = readdirSync(path.join(base, d1))[0];
const CH = path.join(base, d1, d2, 'chrome-headless-shell');
const url = 'file://' + path.resolve(path.dirname(new URL(import.meta.url).pathname), '..', 'index.html') + (process.argv[2] || '#theme=dark');
const port = 9333;
const proc = spawn(CH, ['--no-sandbox', '--disable-gpu', '--hide-scrollbars', `--remote-debugging-port=${port}`, '--window-size=1440,900', 'about:blank'], { env: { ...process.env, TZ: 'Asia/Shanghai' } });
const sleep = ms => new Promise(r => setTimeout(r, ms));
let ws, id = 0; const pend = {}; const logs = [];
async function connect() {
  for (let i = 0; i < 50; i++) { try { const r = await fetch(`http://127.0.0.1:${port}/json`); const j = await r.json(); const p = j.find(x => x.type === 'page'); if (p) return p.webSocketDebuggerUrl; } catch (e) { } await sleep(200); }
  throw new Error('no chrome');
}
function send(method, params = {}) { return new Promise(res => { const i = ++id; pend[i] = res; ws.send(JSON.stringify({ id: i, method, params })); }); }
async function ev(expr) { const r = await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true }); if (r.result.exceptionDetails) throw new Error(JSON.stringify(r.result.exceptionDetails)); return r.result.result.value; }
async function waitFor(expr, ms = 60000, label = expr) { const t = Date.now(); while (Date.now() - t < ms) { if (await ev(expr)) return true; await sleep(250); } throw new Error('超时：' + label); }
const click = (sel) => ev(`(()=>{const e=document.querySelector(${JSON.stringify(sel)}); if(!e) throw new Error('无元素 ${sel.replace(/'/g, '')}'); e.click(); return true})()`).then(() => sleep(150));
const ok = (m) => console.log('✓', m);
try {
  ws = new WebSocket(await connect());
  await new Promise(r => ws.onopen = r);
  ws.onmessage = (m) => { const j = JSON.parse(m.data); if (j.id && pend[j.id]) { pend[j.id](j); delete pend[j.id]; } if (j.method === 'Runtime.consoleAPICalled' && ['error', 'warning'].includes(j.params.type)) logs.push(j.params.args.map(a => a.value || a.description).join(' ')); if (j.method === 'Runtime.exceptionThrown') logs.push('EXC ' + JSON.stringify(j.params.exceptionDetails.exception?.description || j.params.exceptionDetails.text)); };
  await send('Runtime.enable'); await send('Page.enable');
  await send('Page.navigate', { url }); await sleep(800);
  await waitFor(`document.querySelectorAll('.slist .it').length>=6`, 5000, '会话列表'); ok('侧栏会话 ' + await ev(`document.querySelectorAll('.slist .it').length`) + ' 个');
  await waitFor(`!!document.querySelector('.fold')`, 5000, '第 1 轮折叠'); ok('第 1 轮已折叠：' + await ev(`document.querySelector('.fold').textContent`));
  await waitFor(`!!document.querySelector('.subc .wav:not(.done)')`, 20000, '子代理波浪进度'); ok('子代理运行中（波浪进度）');
  await waitFor(`!!document.querySelector('.card.ask .bgp')`, 60000, 'ask_user'); ok('出现 ask_user 卡片');
  await click('.card.ask .bgp .btn:nth-child(2)'); await sleep(100);
  await click('.card.ask [data-act=askMore]'); await sleep(100);
  await ev(`document.querySelector('.freetx').value='core/model 那处下次再说'`);
  await click('.card.ask [data-act=askSend]');
  await waitFor(`document.querySelector('.card.ask .done-note')?.textContent.includes('只改两处')`, 3000, '回答生效'); ok('回答 ask_user：只改两处 + 补充说明');
  await waitFor(`!!document.querySelector('.card.perm [data-d=once]')`, 60000, '权限申请'); ok('出现权限申请卡片：' + await ev(`document.querySelector('.card.perm b').textContent`));
  await click('.card.perm [data-d=once]');
  await waitFor(`[...document.querySelectorAll('.fold')].length>=2`, 60000, '第 2 轮完成折叠'); ok('第 2 轮完成并折叠：' + await ev(`[...document.querySelectorAll('.fold')].pop().textContent`));
  ok('最终回复：' + (await ev(`[...document.querySelectorAll('.col .md')].pop().textContent`)).slice(0, 40) + '…');
  await click('.fold:last-of-type'); await sleep(200);
  ok('展开后可见步骤行 ' + await ev(`document.querySelectorAll('.foldbody .r').length`) + ' 条');
  await click('.foldbody .r'); await sleep(150); ok('工具行展开：' + await ev(`!!document.querySelector('.foldbody .rx')`));
  // 发消息 + 中断
  await ev(`(()=>{const t=document.querySelector('#input'); t.value='跑一下测试，然后问我'; t.dispatchEvent(new Event('input',{bubbles:true}))})()`); await sleep(120);
  await click('#send');
  await waitFor(`document.querySelector('#send').classList.contains('stop')`, 3000, '停止按钮'); ok('发送后出现停止按钮');
  await waitFor(`!!document.querySelector('.card.ask .bgp')`, 20000, '演示提问');
  await ev(`(()=>{const t=document.querySelector('#input'); t.value='用方案 B'; t.dispatchEvent(new Event('input',{bubbles:true}))})()`); await sleep(120);
  await click('#send');
  await waitFor(`[...document.querySelectorAll('.card.ask .done-note')].pop()?.textContent.includes('方案 B')`, 3000, '用输入框回答'); ok('输入框文字作为 ask_user 回答');
  await waitFor(`!document.querySelector('#send').classList.contains('stop')`, 30000, '回复完成'); ok('固定回复完成');
  await ev(`(()=>{const t=document.querySelector('#input'); t.value='再来一次'; t.dispatchEvent(new Event('input',{bubbles:true}))})()`); await sleep(120); await click('#send');
  await sleep(600); await click('#send'); // 空输入 + 运行中 = 停止
  await waitFor(`[...document.querySelectorAll('.fold')].pop()?.textContent.includes('已中断') || !!document.querySelector('.divider')`, 5000, '中断'); ok('中断后本轮标为已中断');
  // 后台作业
  const jobs = await ev(`document.querySelectorAll('.job').length`); ok('任务栏作业 ' + jobs + ' 个');
  await click('.job'); await waitFor(`!!document.querySelector('.sheet.bottom pre.tail')`, 2000, '作业底部面板'); ok('作业输出面板打开');
  await click('.sheet [data-act=closeSheet]');
  // 子代理树 + 筛选
  await click('[data-act=tree]'); await waitFor(`!!document.querySelector('.sheet.right')`, 2000);
  await click('.sheet.right .tnode[data-act=agentFilter]'); await sleep(200);
  ok('子代理筛选：' + await ev(`document.querySelector('.filterbar')?.textContent.trim()`));
  await click('[data-act=clearFilter]'); await click('.sheet [data-act=closeSheet]');
  // 命令面板 /compact
  await ev(`(()=>{const t=document.querySelector('#input'); t.focus(); t.value='/com'; t.dispatchEvent(new Event('input',{bubbles:true}))})()`); await sleep(120); await sleep(100);
  ok('命令面板项：' + await ev(`[...document.querySelectorAll('#pal .mi')].map(x=>x.textContent).join('|')`));
  await ev(`document.querySelector('#input').dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true}))`); await sleep(200);
  ok('压缩提示：' + await ev(`[...document.querySelectorAll('.divider')].map(x=>x.textContent).pop()`));
  // 权限切换到完全权限（确认对话框）
  await click('[data-act=permChip]'); await sleep(100);
  await click('.menu .mi:nth-of-type(3)'); await waitFor(`!!document.querySelector('.dlg [data-act=confirmOk]')`, 2000, '确认框');
  await click('.dlg [data-act=confirmOk]'); await waitFor(`document.querySelector('.permc').classList.contains('danger')`, 2000, '权限变更'); ok('权限切到完全权限（经确认）');
  // 计划会话
  await click('.it[data-id=s_plan]'); await waitFor(`!!document.querySelector('[data-act=planApprove]')`, 3000, '计划卡'); ok('计划会话：计划卡待批准');
  await click('[data-act=planApprove]');
  await waitFor(`!!document.querySelector('.card.perm [data-d=session]')`, 15000, '计划内权限'); await click('.card.perm [data-d=session]');
  await waitFor(`[...document.querySelectorAll('.fold')].length>=1 && !document.querySelector('#send.stop')`, 30000, '计划执行完'); ok('计划执行完成：' + (await ev(`[...document.querySelectorAll('.col .md')].pop().textContent`)).slice(0, 30));
  // 新会话
  await click('.fab'); await waitFor(`!!document.querySelector('.dlg input[data-f=title]')`, 2000);
  await ev(`(()=>{const i=document.querySelector('.dlg input[data-f=title]'); i.value='E2E 新会话'; i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
  await click('.pcard[data-v=minimal]'); await sleep(100);
  ok('切换预设后名称保留：' + await ev(`document.querySelector('.dlg input[data-f=title]').value`));
  await click('[data-act=createSession]'); await waitFor(`document.querySelector('.top h2')?.textContent==='E2E 新会话'`, 3000, '新会话');
  ok('新会话创建，空状态：' + await ev(`!!document.querySelector('.empty')`) + '，预设芯片：' + await ev(`document.querySelector('.top .chip').textContent`));
  // 重命名 + 删除
  await click('[data-act=more]'); await click('.menu .mi:nth-of-type(1)');
  await ev(`(()=>{const i=document.querySelector('.dlg input[data-f=title]'); i.value='改名后'; i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
  await click('[data-act=doRename]'); await waitFor(`document.querySelector('.top h2').textContent==='改名后'`, 2000, '重命名'); ok('重命名');
  await click('[data-act=more]'); await click('.menu .mi.danger'); await click('.dlg [data-act=confirmOk]');
  await waitFor(`document.querySelector('.top h2').textContent!=='改名后'`, 2000, '删除'); ok('删除会话');
  // 设置：主题切换
  await click('[data-act=settings]'); await click('[data-act=setTheme][data-v=light]'); ok('主题：' + await ev(`document.documentElement.dataset.theme`));
  await click('[data-act=setTheme][data-v=system]'); await click('.dlg [data-act=dlgClose]');
  await click('[data-act=settings]'); await click('[data-act=simDisconnect]'); await waitFor(`!!document.querySelector('.banner')`, 1000); ok('断线横幅出现');
  console.log(logs.length ? '控制台问题：\n' + logs.join('\n') : '控制台无错误/警告');
} catch (e) { console.error('✗', e.message); console.log(logs.join('\n')); process.exitCode = 1; }
finally { proc.kill(); process.exit(); }
