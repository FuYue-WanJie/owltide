/* OwlTide Web UI 原型 · app.js
 * 只从事件流渲染界面（见 README「事件 schema」）。数据源二选一：
 *   MockSource（mock.js，默认）  /  HttpSource（真实后端：SSE + fetch，地址加 ?source=http）
 * 原生 JS，无依赖，无构建步骤。图标用 Material Symbols Rounded 的码点（不用连字）。
 */
(function () {
'use strict';

// @@GENERATED-BEGIN（由 tools/build_fonts.py 生成，勿手改）
const ICONS = {"account_tree":59770,"add":57669,"arrow_upward":58840,"block":57395,"bolt":59915,"build":59497,"cancel":58825,"chat_bubble":57546,"check":58826,"check_circle":59500,"checklist":59057,"chevron_right":58377,"close":57676,"compress":59725,"contrast":60215,"dark_mode":58652,"database":61966,"delete":59506,"description":59507,"do_not_disturb_on":57692,"done_all":59511,"download":57713,"drive_file_rename_outline":59810,"edit":57680,"edit_note":59205,"edit_square":63629,"error":57344,"expand_less":58830,"expand_more":58831,"filter_alt":61263,"flag":57683,"help":59527,"hub":59892,"info":59534,"key":59196,"language":59540,"layers_clear":58684,"light_mode":58648,"lock":59533,"memory":58146,"menu":58834,"more_vert":58836,"nightlight":61278,"note_add":59548,"pause":57396,"person":59389,"play_arrow":57399,"rate_review":58720,"replay":57410,"search":59574,"send":57699,"settings":59576,"shield":59227,"stop":57415,"terminal":60302,"travel_explore":58075,"visibility":58391,"warning":57346,"wifi_off":58952};
const SHAPES = {"4-sided-cookie":"M230.389 50.473C293.109 23.2328 356.767 86.8908 329.527 149.611L325.023 159.981C316.707 179.13 316.707 200.87 325.023 220.019L329.527 230.389C356.767 293.109 293.109 356.767 230.389 329.527L220.019 325.023C200.87 316.707 179.13 316.707 159.981 325.023L149.611 329.527C86.8908 356.767 23.2328 293.109 50.473 230.389L54.9768 220.019C63.2934 200.87 63.2934 179.13 54.9768 159.981L50.473 149.611C23.2328 86.8908 86.8908 23.2328 149.611 50.473L159.981 54.9768C179.13 63.2934 200.87 63.2934 220.019 54.9768L230.389 50.473Z","7-sided-cookie":"M142.67 51.7842C146.243 48.6394 148.029 47.067 149.671 45.7954C173.425 27.4015 206.575 27.4015 230.329 45.7954C231.971 47.067 233.757 48.6394 237.33 51.7842C238.526 52.8372 239.124 53.3636 239.724 53.8672C248.136 60.9247 258.171 65.7683 268.92 67.9594C269.688 68.1158 270.471 68.2562 272.038 68.537C276.719 69.3756 279.059 69.7949 281.075 70.2889C310.234 77.4346 330.902 103.411 331.364 133.493C331.396 135.573 331.283 137.953 331.057 142.713C330.982 144.307 330.944 145.104 330.925 145.888C330.665 156.88 333.143 167.763 338.136 177.553C338.493 178.252 338.872 178.953 339.63 180.356C341.894 184.547 343.026 186.642 343.897 188.53C356.503 215.834 349.127 248.226 325.949 267.344C324.347 268.666 322.42 270.061 318.566 272.852C317.276 273.787 316.63 274.254 316.007 274.729C307.27 281.377 300.326 290.105 295.803 300.122C295.48 300.837 295.169 301.571 294.547 303.04C292.69 307.427 291.761 309.62 290.832 311.48C277.393 338.382 247.526 352.798 218.162 346.556C216.132 346.124 213.842 345.484 209.262 344.204C207.728 343.776 206.962 343.562 206.203 343.369C195.569 340.668 184.431 340.668 173.797 343.369C173.038 343.562 172.272 343.776 170.738 344.204C166.158 345.484 163.868 346.124 161.838 346.556C132.474 352.798 102.607 338.382 89.168 311.48C88.2388 309.62 87.3102 307.427 85.453 303.04C84.8311 301.571 84.5202 300.837 84.1975 300.122C79.6741 290.105 72.7297 281.377 63.993 274.729C63.3696 274.254 62.7244 273.787 61.434 272.852C57.5801 270.061 55.6532 268.666 54.0507 267.344C30.873 248.226 23.4965 215.834 36.1027 188.53C36.9742 186.642 38.1062 184.547 40.3703 180.356C41.1283 178.953 41.5074 178.252 41.8636 177.553C46.8568 167.763 49.3353 156.88 49.0745 145.888C49.0559 145.104 49.0182 144.307 48.9426 142.713C48.7168 137.953 48.6039 135.573 48.6359 133.493C49.0982 103.411 69.7665 77.4346 98.9252 70.2889C100.941 69.7949 103.281 69.3756 107.962 68.537C109.529 68.2562 110.312 68.1158 111.08 67.9594C121.829 65.7683 131.864 60.9247 140.276 53.8672C140.876 53.3636 141.474 52.8372 142.67 51.7842Z","9-sided-cookie":"M154.828 43.2756C156.574 41.8498 157.448 41.1369 158.245 40.535C177.03 26.3548 202.97 26.3548 221.755 40.535C222.552 41.1369 223.425 41.8498 225.172 43.2756C225.952 43.9121 226.342 44.2303 226.727 44.5333C235.567 51.4788 246.406 55.4147 257.652 55.7636C258.143 55.7788 258.647 55.785 259.654 55.7975C261.911 55.8255 263.039 55.8395 264.037 55.8898C287.563 57.0742 307.435 73.7107 312.689 96.6205C312.912 97.5928 313.121 98.6991 313.541 100.911C313.728 101.899 313.822 102.393 313.922 102.872C316.219 113.862 321.986 123.828 330.377 131.308C330.743 131.635 331.125 131.962 331.888 132.618C333.599 134.087 334.454 134.821 335.187 135.5C352.445 151.495 356.95 176.983 346.215 197.903C345.76 198.791 345.208 199.773 344.104 201.737C343.611 202.613 343.364 203.052 343.132 203.483C337.812 213.375 335.809 224.708 337.418 235.82C337.488 236.304 337.569 236.8 337.732 237.792C338.096 240.014 338.278 241.125 338.402 242.115C341.318 265.436 328.347 287.851 306.647 296.991C305.726 297.379 304.67 297.778 302.559 298.574C301.617 298.929 301.146 299.107 300.69 299.289C290.241 303.455 281.406 310.852 275.48 320.395C275.221 320.811 274.964 321.243 274.449 322.107C273.297 324.043 272.721 325.011 272.178 325.849C259.387 345.584 235.011 354.436 212.498 347.521C211.543 347.228 210.477 346.856 208.347 346.112C207.396 345.78 206.921 345.614 206.455 345.461C195.767 341.951 184.233 341.951 173.545 345.461C173.079 345.614 172.603 345.78 171.652 346.112C169.522 346.856 168.457 347.228 167.502 347.521C144.989 354.436 120.613 345.584 107.822 325.849C107.279 325.011 106.703 324.043 105.55 322.107C105.036 321.243 104.779 320.811 104.52 320.395C98.5939 310.852 89.7583 303.455 79.3096 299.289C78.8539 299.107 78.3827 298.929 77.4404 298.574C75.3294 297.778 74.274 297.379 73.3529 296.991C51.6523 287.851 38.6819 265.436 41.598 242.115C41.7218 241.125 41.9039 240.014 42.2682 237.792C42.4308 236.8 42.5121 236.304 42.5822 235.82C44.1908 224.708 42.188 213.375 36.8675 203.483C36.6354 203.052 36.389 202.613 35.8962 201.737C34.7921 199.773 34.2401 198.791 33.7845 197.903C23.0499 176.983 27.5544 151.495 44.8128 135.5C45.5454 134.821 46.4007 134.087 48.1113 132.618C48.875 131.962 49.2568 131.635 49.6228 131.308C58.0134 123.828 63.7804 113.862 66.0777 102.872C66.1779 102.393 66.2715 101.899 66.4588 100.911C66.8783 98.699 67.088 97.5928 67.311 96.6204C72.5652 73.7107 92.4369 57.0742 115.962 55.8898C116.961 55.8395 118.089 55.8255 120.346 55.7975C121.353 55.785 121.857 55.7788 122.347 55.7636C133.594 55.4147 144.432 51.4788 153.272 44.5333C153.658 44.2303 154.048 43.9121 154.828 43.2756Z","circle":"M350 190C350 278.366 278.366 350 190 350C101.634 350 30 278.366 30 190C30 101.634 101.634 30 190 30C278.366 30 350 101.634 350 190Z","pentagon":"M155.064 49.459C176.093 34.1803 204.569 34.1803 225.598 49.459L322.926 120.171C343.955 135.45 352.754 162.532 344.722 187.253L307.546 301.668C299.514 326.39 276.476 343.127 250.483 343.127H130.18C104.186 343.127 81.1489 326.39 73.1164 301.668L35.9407 187.253C27.9082 162.532 36.7077 135.45 57.737 120.171L155.064 49.459Z","puffy":"M371.982 187.559C371.686 165.488 353.541 147.816 331.439 148.112C330.218 148.112 329.016 148.204 327.832 148.334C328.757 147.576 329.663 146.799 330.532 145.949C346.365 130.551 346.698 105.226 331.291 89.4031C330.384 88.4788 329.478 87.5546 328.553 86.6673C312.721 71.2692 287.4 71.6019 271.974 87.4252C271.123 88.294 270.347 89.1997 269.588 90.124C269.718 88.9409 269.792 87.7394 269.81 86.5194C270.125 64.4482 252.443 46.3142 230.359 46C229.711 46 229.064 46 228.417 46H227.103C210.734 46 196.696 55.8341 190.5 69.9013C184.304 55.8341 170.247 46 153.897 46H152.583C151.936 46 151.289 46 150.641 46C128.557 46.2958 110.875 64.4297 111.171 86.5194C111.171 87.7394 111.264 88.9409 111.393 90.124C110.635 89.1997 109.858 88.294 109.007 87.4252C93.6001 71.6019 68.2608 71.2692 52.4283 86.6673C51.5035 87.573 50.5787 88.4788 49.6909 89.4031C34.2839 105.226 34.6168 130.532 50.4493 145.949C51.3186 146.799 52.2249 147.576 53.1497 148.334C51.9659 148.204 50.7637 148.13 49.543 148.112C27.4589 147.816 9.31443 165.488 9 187.559C9 188.206 9 188.853 9 189.5C9 190.147 9 190.794 9 191.441C9.29593 213.512 27.4404 231.184 49.543 230.888C50.7637 230.888 51.9659 230.796 53.1497 230.666C52.2249 231.424 51.3186 232.201 50.4493 233.051C34.6168 248.449 34.2839 273.774 49.6909 289.597C50.5972 290.521 51.5035 291.445 52.4283 292.333C68.2608 307.731 93.5816 307.398 109.007 291.575C109.858 290.706 110.635 289.8 111.393 288.876C111.264 290.059 111.19 291.261 111.171 292.481C110.875 314.552 128.539 332.704 150.641 333C151.289 333 151.936 333 152.583 333H153.897C170.266 333 184.304 323.166 190.5 309.099C196.696 323.166 210.753 333 227.103 333H228.417C229.064 333 229.711 333 230.359 333C252.443 332.704 270.125 314.57 269.829 292.481C269.829 291.261 269.736 290.059 269.607 288.876C270.365 289.8 271.142 290.706 271.993 291.575C287.4 307.398 312.739 307.731 328.572 292.333C329.496 291.427 330.421 290.521 331.309 289.597C346.716 273.774 346.383 248.468 330.551 233.051C329.681 232.201 328.775 231.424 327.85 230.666C329.034 230.796 330.236 230.87 331.457 230.888C353.541 231.184 371.704 213.531 372 191.441C372 190.794 372 190.147 372 189.5C372 188.853 372 188.206 372 187.559H371.982Z","soft-burst":"M175.147 33.1508C181.983 22.2831 198.017 22.2831 204.853 33.1508L221.238 59.2009C225.731 66.3458 234.797 69.2506 242.692 66.0751L271.475 54.4972C283.482 49.6671 296.455 58.9613 295.507 71.7154L293.235 102.288C292.612 110.673 298.215 118.278 306.494 120.284L336.681 127.601C349.275 130.653 354.23 145.692 345.861 155.461L325.8 178.877C320.298 185.3 320.298 194.7 325.8 201.123L345.861 224.539C354.23 234.308 349.275 249.347 336.681 252.399L306.494 259.716C298.215 261.722 292.612 269.327 293.235 277.712L295.507 308.285C296.455 321.039 283.482 330.333 271.475 325.503L242.692 313.925C234.797 310.749 225.731 313.654 221.238 320.799L204.853 346.849C198.017 357.717 181.983 357.717 175.147 346.849L158.762 320.799C154.269 313.654 145.203 310.749 137.308 313.925L108.525 325.503C96.5177 330.333 83.5454 321.039 84.4931 308.285L86.7649 277.712C87.388 269.327 81.785 261.722 73.5056 259.716L43.3186 252.399C30.7252 249.347 25.7702 234.308 34.1391 224.539L54.1997 201.123C59.7018 194.7 59.7018 185.3 54.1997 178.877L34.1391 155.461C25.7702 145.692 30.7252 130.653 43.3186 127.601L73.5056 120.284C81.785 118.278 87.388 110.673 86.7649 102.288L84.4931 71.7154C83.5454 58.9613 96.5177 49.6671 108.525 54.4972L137.308 66.0751C145.203 69.2506 154.269 66.3458 158.762 59.201L175.147 33.1508Z","sunny":"M276.453 68.8118C286.405 69.4881 291.381 69.8263 295.404 71.5853C301.223 74.1305 305.87 78.7766 308.415 84.5965C310.174 88.6186 310.512 93.5948 311.188 103.547L312.732 126.259C313.005 130.284 313.142 132.296 313.579 134.219C314.212 136.997 315.31 139.648 316.827 142.059C317.877 143.728 319.203 145.248 321.856 148.288L336.824 165.438C343.384 172.954 346.663 176.712 348.263 180.8C350.579 186.715 350.579 193.285 348.263 199.2C346.663 203.288 343.384 207.046 336.824 214.562L321.856 231.712C319.203 234.752 317.877 236.272 316.827 237.941C315.31 240.352 314.212 243.003 313.579 245.781C313.142 247.704 313.005 249.716 312.732 253.741L311.188 276.453C310.512 286.405 310.174 291.381 308.415 295.404C305.87 301.223 301.223 305.87 295.404 308.415C291.381 310.174 286.405 310.512 276.453 311.188L253.741 312.732C249.716 313.005 247.704 313.142 245.781 313.579C243.003 314.212 240.352 315.31 237.941 316.827C236.272 317.877 234.752 319.203 231.712 321.856L214.562 336.824C207.046 343.384 203.288 346.663 199.2 348.263C193.285 350.579 186.715 350.579 180.8 348.263C176.712 346.663 172.954 343.384 165.438 336.824L148.288 321.856C145.248 319.203 143.728 317.877 142.059 316.827C139.648 315.31 136.997 314.212 134.219 313.579C132.296 313.142 130.284 313.005 126.259 312.732L103.547 311.188C93.5947 310.512 88.6186 310.174 84.5965 308.415C78.7766 305.87 74.1305 301.223 71.5853 295.404C69.8263 291.381 69.4881 286.405 68.8118 276.453L67.2684 253.741C66.9949 249.716 66.8581 247.704 66.4206 245.781C65.7883 243.003 64.6903 240.352 63.173 237.941C62.123 236.272 60.7965 234.752 58.1437 231.712L43.1756 214.562C36.6164 207.046 33.3369 203.288 31.7366 199.2C29.4211 193.285 29.4211 186.715 31.7366 180.8C33.3369 176.712 36.6164 172.954 43.1756 165.438L58.1437 148.288C60.7965 145.248 62.123 143.728 63.173 142.059C64.6903 139.648 65.7883 136.997 66.4206 134.219C66.8581 132.296 66.9949 130.284 67.2684 126.259L68.8118 103.547C69.4881 93.5948 69.8263 88.6186 71.5853 84.5965C74.1305 78.7766 78.7766 74.1305 84.5965 71.5853C88.6186 69.8263 93.5948 69.4881 103.547 68.8118L126.259 67.2684C130.284 66.9949 132.296 66.8581 134.219 66.4206C136.997 65.7883 139.648 64.6903 142.059 63.173C143.728 62.123 145.248 60.7966 148.288 58.1437L165.438 43.1756C172.954 36.6164 176.712 33.3369 180.8 31.7366C186.715 29.4211 193.285 29.4211 199.2 31.7366C203.288 33.3369 207.046 36.6164 214.562 43.1756L231.712 58.1437C234.752 60.7966 236.272 62.123 237.941 63.173C240.352 64.6903 243.003 65.7883 245.781 66.4206C247.704 66.8581 249.716 66.9949 253.741 67.2684L276.453 68.8118Z"};
// @@GENERATED-END

// ---------------------------------------------------------------- 常量
// 预设是一个列表，以后可以继续加
const PRESETS = [
  { id: 'router', name: '路由', icon: 'hub', tag: '默认', desc: '主代理只拆解和委派，不直接动手：general（可写）、explore（只读）、review（只读）、plan。适合多步骤的开发任务。' },
  { id: 'single', name: '单代理', icon: 'person', desc: '一个代理，完整工具集，自己读写文件、运行命令。适合小改动和对话式排查。' },
  { id: 'minimal', name: '极简', icon: 'bolt', desc: '只有 run_shell 和文件编辑，固定的短提示词，开销最低。' }
];
const PERMS = [
  { id: 'read-only', name: '只读', icon: 'visibility', desc: '只能读文件、运行只读命令' },
  { id: 'workspace-write', name: '工作区可写', icon: 'shield', desc: '可以改工作区内的文件；联网和工作区外写入需要申请', tag: '默认' },
  { id: 'danger-full-access', name: '完全权限', icon: 'warning', desc: '不受限制：联网、工作区外写入、任意命令都不再确认', danger: true }
];
const MODELS = [
  { id: 'nemotron-3.5-lightning', desc: '默认 · 快' },
  { id: 'super-vl', desc: '多模态 · 能看图，较慢' }
];
const ROLES = {
  main: { name: '主代理', shape: '7-sided-cookie', icon: 'nightlight', fill: '--p', on: '--onp' },
  general: { name: 'general', shape: 'sunny', icon: 'edit', fill: '--pc', on: '--onpc', write: true },
  explore: { name: 'explore', shape: '4-sided-cookie', icon: 'travel_explore', fill: '--tc', on: '--ontc' },
  review: { name: 'review', shape: '4-sided-cookie', icon: 'rate_review', fill: '--tc', on: '--ontc' },
  plan: { name: 'plan', shape: 'pentagon', icon: 'checklist', fill: '--sc', on: '--onsc' }
};
const TOOLS = {
  run_shell: { icon: 'terminal', verb: '运行命令' },
  edit: { icon: 'edit_note', verb: '编辑' },
  write_file: { icon: 'note_add', verb: '写入' },
  read: { icon: 'description', verb: '读取' },
  grep: { icon: 'search', verb: '搜索' },
  web_fetch: { icon: 'language', verb: '抓取网页' },
  job_output: { icon: 'terminal', verb: '读取作业输出' },
  job_kill: { icon: 'cancel', verb: '终止作业' }
};
const COMMANDS = [
  { cmd: '/plan', icon: 'checklist', desc: '切换计划模式：先出计划，批准后再执行' },
  { cmd: '/compact', icon: 'compress', desc: '压缩上下文（会话记录不变）' },
  { cmd: '/model', icon: 'memory', desc: '切换模型' },
  { cmd: '/clear', icon: 'layers_clear', desc: '清空上下文，从头开始（记录保留）' },
  { cmd: '/jobs', icon: 'terminal', desc: '查看后台作业' }
];
const MENTION_FILES = ['core/tool/jobctl_test.go', 'core/tool/jobctl.go', 'core/model/client_test.go', 'core/sessionlog/log.go', 'scripts/secretscan', 'WORKLOG.md', 'AGENTS.md', 'docs/design/p2b-m0.md', 'go.mod'];
const ERR_NAMES = { model_error: '模型错误', router_violation: '路由违规', mock_error: '内部错误' };
const isPhone = () => window.matchMedia('(max-width:760px)').matches;

// ---------------------------------------------------------------- 工具函数
const $ = (s, r) => (r || document).querySelector(s);
const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
function ic(name, cls, style) {
  const cp = ICONS[name];
  if (cp == null) { console.warn('缺图标', name); return ''; }
  return '<span class="ms ' + (cls || '') + '"' + (style ? ' style="' + style + '"' : '') + ' aria-hidden="true">&#x' + cp.toString(16) + ';</span>';
}
function shp(name, fill, size, icon, on, isz) {
  const d = SHAPES[name] || SHAPES.circle || '';
  return '<span class="shp" style="width:' + size + 'px;height:' + size + 'px"><svg viewBox="0 0 380 380" aria-hidden="true"><path d="' + d + '" style="fill:var(' + fill + ')"/></svg>' +
    '<span class="in">' + (icon ? ic(icon, 'f', 'color:var(' + on + ');font-size:' + (isz || Math.round(size * .55)) + 'px') : '') + '</span></span>';
}
function roleShape(role, size) { const r = ROLES[role] || ROLES.explore; return shp(r.shape, r.fill, size, r.icon, r.on); }
function spinner() { return '<svg class="spin" viewBox="0 0 16 16" aria-label="进行中"><circle cx="8" cy="8" r="6" fill="none" stroke-width="2.2"/><path d="M8 2 A6 6 0 0 1 13.6 10.2" fill="none" stroke-width="2.2" stroke-linecap="round"/></svg>'; }
let waveN = 0;
function wave(frac, done) {
  const W = 600, H = 12, end = Math.max(16, W * Math.min(1, frac));
  const id = 'wc' + (++waveN);
  if (done) return '<svg class="wav done" viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none"><line class="w" x1="3" y1="6" x2="' + (W - 3) + '" y2="6" stroke-width="4" stroke-linecap="round" vector-effect="non-scaling-stroke" style="animation:none"/></svg>';
  let p = 'M-40 6';
  for (let x = -40; x <= end + 40; x += 2) p += ' L' + x + ' ' + (6 + 2.4 * Math.sin(2 * Math.PI * x / 20)).toFixed(2);
  return '<svg class="wav" viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none" role="progressbar" aria-valuenow="' + Math.round(frac * 100) + '">' +
    '<defs><clipPath id="' + id + '"><rect x="0" y="0" width="' + end + '" height="' + H + '"/></clipPath></defs>' +
    '<g clip-path="url(#' + id + ')"><path class="w" d="' + p + '" fill="none" stroke-width="4" stroke-linecap="round" vector-effect="non-scaling-stroke"/></g>' +
    (end + 10 < W - 3 ? '<line class="trk" x1="' + (end + 10) + '" y1="6" x2="' + (W - 3) + '" y2="6" stroke-width="4" stroke-linecap="round" vector-effect="non-scaling-stroke"/>' : '') +
    '<circle class="end" cx="' + (W - 3) + '" cy="6" r="2"/></svg>';
}
function ring(pct) {
  const r = 5, C = 2 * Math.PI * r, v = Math.max(0, Math.min(1, pct));
  return '<svg class="ring" viewBox="0 0 14 14"><circle class="bgc" cx="7" cy="7" r="' + r + '"/><circle class="fg" cx="7" cy="7" r="' + r + '" stroke-dasharray="' + (C * v).toFixed(2) + ' ' + C.toFixed(2) + '" transform="rotate(-90 7 7)"/></svg>';
}
function md(t) {
  const parts = esc(t).split(/\n{2,}/);
  return parts.map(p => '<p>' + p.replace(/`([^`]+)`/g, '<code>$1</code>').replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>').replace(/\n/g, '<br>') + '</p>').join('');
}
function fmtShort(ms) {
  if (ms == null) return '';
  if (ms < 1000) return ms + 'ms';
  if (ms < 60000) return (ms / 1000).toFixed(1) + 's';
  return fmtClock(ms);
}
function fmtClock(ms) { const s = Math.max(0, Math.floor(ms / 1000)); return Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0'); }
function fmtLong(ms) { const s = Math.max(0, Math.round(ms / 1000)); const m = Math.floor(s / 60); return m ? m + ' 分 ' + (s % 60) + ' 秒' : s + ' 秒'; }
function fmtTok(n) { n = n || 0; return n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1000 ? (n / 1000).toFixed(n >= 1e4 ? 0 : 1) + 'K' : String(n); }
function dayKey(ts) { const d = new Date(ts); return d.getFullYear() + '-' + d.getMonth() + '-' + d.getDate(); }
function hhmm(ts) { const d = new Date(ts); return String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0'); }
function mdDate(ts) { const d = new Date(ts); return (d.getMonth() + 1) + '月' + d.getDate() + '日'; }
function hostOf(u) { try { return new URL(u).host; } catch (e) { return String(u).replace(/^\w+:\/\//, '').split('/')[0]; } }
const permOf = (id) => PERMS.find(p => p.id === id) || PERMS[1];
const presetOf = (id) => PRESETS.find(p => p.id === id) || PRESETS[0];

// ---------------------------------------------------------------- 设置
const DEF_SETTINGS = { theme: 'system', density: 'comfortable', showStats: true, defModel: 'nemotron-3.5-lightning', defPreset: 'router', defPerm: 'workspace-write' };
let SET = Object.assign({}, DEF_SETTINGS);
try { Object.assign(SET, JSON.parse(localStorage.getItem('owltide.settings') || '{}')); } catch (e) { /* file:// 下可能不可用 */ }
function saveSettings() { try { localStorage.setItem('owltide.settings', JSON.stringify(SET)); } catch (e) { } }
const HASH = Object.fromEntries(location.hash.replace(/^#/, '').split('&').filter(Boolean).map(kv => kv.split('=').map(decodeURIComponent)));
const mq = window.matchMedia('(prefers-color-scheme: dark)');
function applyTheme() {
  const t = HASH.theme || SET.theme;
  document.documentElement.dataset.theme = t === 'system' ? (mq.matches ? 'dark' : 'light') : t;
  document.documentElement.dataset.density = SET.density;
}
mq.addEventListener && mq.addEventListener('change', applyTheme);
applyTheme();

// ---------------------------------------------------------------- 状态
const S = { sessions: new Map(), cur: null, conn: 'connecting' };
const UI = {
  q: '', filter: null, expanded: new Set(), folds: new Set(), askSel: {}, askText: new Set(),
  dialog: null, form: {}, sheet: null, taskOpen: null, confirm: null, pal: null
};

function newSession(ev) {
  return {
    id: ev.session_id, title: ev.title, preset: ev.preset, permission: ev.permission, model: ev.model, workspace: ev.workspace,
    plan_mode: !!ev.plan_mode, created_ts: ev.created_ts || ev.ts, updated_ts: ev.ts,
    turns: [], turnMap: {}, items: {}, agents: {}, agentOrder: [], jobs: {}, jobOrder: [], todos: [], goal: null, goal_status: 'running',
    stats: null, events: [], lastSeq: 0
  };
}
function addItem(s, t, key, item) {
  if (!s.items[key]) { s.items[key] = item; if (t) t.items.push(key); }
  return s.items[key];
}
function apply(ev) {
  let s = S.sessions.get(ev.session_id);
  if (ev.type === 'session.created') { if (!s) { s = newSession(ev); S.sessions.set(s.id, s); } }
  if (!s) return;
  s.events.push(ev); s.lastSeq = ev.seq || s.lastSeq; s.updated_ts = Math.max(s.updated_ts, ev.ts || 0);
  const t = ev.turn_id ? s.turnMap[ev.turn_id] : null;
  switch (ev.type) {
    case 'session.updated':
      ['title', 'permission', 'model', 'plan_mode'].forEach(k => { if (ev[k] !== undefined) s[k] = ev[k]; });
      break;
    case 'session.deleted':
      S.sessions.delete(s.id);
      if (S.cur === s.id) S.cur = sortedSessions()[0] ? sortedSessions()[0].id : null;
      break;
    case 'turn.started': {
      const nt = { id: ev.turn_id, text: (ev.input && ev.input.text) || '', plan_mode: !!ev.plan_mode, status: 'running', started_ts: ev.ts, items: [], steps: 0 };
      s.turns.push(nt); s.turnMap[nt.id] = nt; break;
    }
    case 'message.delta': {
      const it = addItem(s, t, 'm:' + ev.message_id, { kind: 'msg', id: ev.message_id, agent_id: ev.agent_id, text: '', done: false });
      it.text += ev.text || ''; break;
    }
    case 'message.done': {
      const it = s.items['m:' + ev.message_id]; if (it) { it.done = true; it.final = !!ev.final; if (ev.text) it.text = ev.text; it.interrupted = !!ev.interrupted; } break;
    }
    case 'tool.started':
      addItem(s, t, 't:' + ev.tool_call_id, { kind: 'tool', id: ev.tool_call_id, tool: ev.tool, agent_id: ev.agent_id, args: ev.args || {}, status: 'running', output: '', started_ts: ev.ts });
      if (t) t.steps++;
      break;
    case 'tool.output': {
      const it = s.items['t:' + ev.tool_call_id]; if (it) { it.output += ev.chunk || ''; if (it.output.length > 65536) it.output = it.output.slice(-65536); } break;
    }
    case 'tool.finished': {
      const it = s.items['t:' + ev.tool_call_id]; if (it) { it.status = ev.status; it.duration_ms = ev.duration_ms; it.result = ev.result || {}; } break;
    }
    case 'agent.spawned': {
      const a = { id: ev.agent_id, parent_id: ev.parent_id || 'main', role: ev.role, mode: ev.mode, task: ev.task, status: 'running', progress: 0, steps: [], tokens: 0, started_ts: ev.ts, turn_id: ev.turn_id };
      s.agents[a.id] = a; s.agentOrder.push(a.id);
      if (a.parent_id === 'main') addItem(s, t, 'a:' + a.id, { kind: 'agent', id: a.id, agent_id: a.id });
      break;
    }
    case 'agent.progress': {
      const a = s.agents[ev.agent_id]; if (!a) break;
      if (ev.progress != null) a.progress = ev.progress;
      if (ev.tokens != null) a.tokens = ev.tokens;
      if (ev.step) { const i = a.steps.findIndex(x => x.id === ev.step.id); if (i >= 0) a.steps[i] = ev.step; else a.steps.push(ev.step); }
      break;
    }
    case 'agent.finished': {
      const a = s.agents[ev.agent_id]; if (!a) break;
      a.status = ev.status; a.summary = ev.summary; a.finished_ts = ev.ts; if (ev.tokens != null) a.tokens = ev.tokens;
      if (ev.status === 'done') a.progress = 1;
      break;
    }
    case 'ask_user.requested':
      addItem(s, t, 'q:' + ev.ask_id, { kind: 'ask', id: ev.ask_id, agent_id: ev.agent_id, question: ev.question, options: ev.options || [], allow_text: ev.allow_text !== false, default_option: ev.default_option, answered: false });
      if (ev.default_option && UI.askSel[ev.ask_id] === undefined) UI.askSel[ev.ask_id] = ev.default_option;
      break;
    case 'ask_user.answered': { const it = s.items['q:' + ev.ask_id]; if (it) { it.answered = true; it.answer = { option_id: ev.option_id, text: ev.text }; } break; }
    case 'permission.requested':
      addItem(s, t, 'p:' + ev.request_id, { kind: 'perm', id: ev.request_id, agent_id: ev.agent_id, tool: ev.tool, current: ev.current, requested: ev.requested, reason: ev.reason, command: ev.command, decision: null });
      break;
    case 'permission.granted': { const it = s.items['p:' + ev.request_id]; if (it) it.decision = ev.scope || 'once'; break; }
    case 'permission.denied': { const it = s.items['p:' + ev.request_id]; if (it) it.decision = 'deny'; break; }
    case 'plan.proposed':
      Object.values(s.items).forEach(x => { if (x.kind === 'plan' && x.status === 'proposed') x.status = 'superseded'; });
      addItem(s, t, 'pl:' + ev.plan_id, { kind: 'plan', id: ev.plan_id, title: ev.title, steps: (ev.steps || []).map(x => Object.assign({ status: 'pending' }, x)), status: 'proposed', revision: ev.revision || 1 });
      break;
    case 'plan.approved': { const it = s.items['pl:' + ev.plan_id]; if (it) it.status = 'approved'; break; }
    case 'plan.rejected': { const it = s.items['pl:' + ev.plan_id]; if (it) it.status = 'superseded'; break; }
    case 'plan.step_updated': {
      const it = s.items['pl:' + ev.plan_id]; if (!it) break;
      const st = it.steps.find(x => x.id === ev.step_id); if (st) st.status = ev.status;
      if (it.steps.every(x => x.status === 'done')) it.status = 'done';
      break;
    }
    case 'job.started':
      s.jobs[ev.job_id] = { id: ev.job_id, command: ev.command, status: 'running', started_ts: ev.ts, tail: '', bytes: 0 };
      s.jobOrder.push(ev.job_id); break;
    case 'job.output': {
      const j = s.jobs[ev.job_id]; if (!j) break;
      j.tail += ev.chunk || ''; j.bytes += (ev.chunk || '').length;
      if (j.tail.length > 16384) j.tail = j.tail.slice(-16384); // 界面只留末尾；服务端是 1 MiB 环形缓冲
      break;
    }
    case 'job.finished': { const j = s.jobs[ev.job_id]; if (j) { j.status = ev.status; j.exit_code = ev.exit_code; j.finished_ts = ev.ts; } break; }
    case 'todo.updated': s.todos = ev.todos || []; break;
    case 'goal.updated': if (ev.goal !== undefined) s.goal = ev.goal; if (ev.status) s.goal_status = ev.status; break;
    case 'turn.finished': if (t) { t.status = ev.status; t.duration_ms = ev.duration_ms; t.finished_ts = ev.ts; if (ev.steps != null) t.steps = ev.steps; } break;
    case 'stats.updated': s.stats = ev; break;
    case 'context.compacted':
      addItem(s, t || sysTurn(s, ev), 'n:' + ev.seq, { kind: 'note', icon: 'compress', text: '上下文已压缩 · ' + fmtTok(ev.before_tokens) + ' → ' + fmtTok(ev.after_tokens) + ' tok' }); break;
    case 'context.cleared':
      addItem(s, t || sysTurn(s, ev), 'n:' + ev.seq, { kind: 'note', icon: 'layers_clear', text: '上下文已清空，之后的轮次从头开始' }); break;
    case 'error':
      addItem(s, t || sysTurn(s, ev), 'e:' + ev.seq, { kind: 'error', code: ev.code, message: ev.message, agent_id: ev.agent_id, retry_in_ms: ev.retry_in_ms });
      break;
  }
}
const lastTurn = (s) => s.turns[s.turns.length - 1] || null;
// 不属于任何轮次的条目（压缩/清空提示、会话级错误）：运行中的轮次就并进去，否则单独成一条“系统行”
function sysTurn(s, ev) {
  const lt = lastTurn(s);
  if (lt && lt.status === 'running') return lt;
  const st = { id: 'sys' + ev.seq, sys: true, status: 'done', items: [], started_ts: ev.ts };
  s.turns.push(st); s.turnMap[st.id] = st; return st;
}
const realTurns = (s) => s.turns.filter(t => !t.sys);
const isRunning = (s) => { const t = lastTurn(s); return !!t && t.status === 'running'; };
function pendingOf(s) {
  return Object.values(s.items).filter(x => (x.kind === 'ask' && !x.answered) || (x.kind === 'perm' && !x.decision) || (x.kind === 'plan' && x.status === 'proposed'));
}
function sortedSessions() { return [...S.sessions.values()].sort((a, b) => b.updated_ts - a.updated_ts); }
const cur = () => S.sessions.get(S.cur);

// ---------------------------------------------------------------- 数据源
function HttpSource(base) {
  // 真实后端：GET /api/sessions、SSE /api/sessions/:id/events?since=seq，以及 README 里的写入端点（未实现，待后端）
  base = base || '';
  let onEvent, onStatus; const streams = {};
  const post = (path, body) => fetch(base + path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) }).then(r => r.ok ? r.json().catch(() => ({})) : Promise.reject(new Error('HTTP ' + r.status)));
  function open(id) {
    if (streams[id]) return;
    const s = S.sessions.get(id);
    const es = new EventSource(base + '/api/sessions/' + encodeURIComponent(id) + '/events?since=' + (s ? s.lastSeq : 0));
    es.onmessage = (m) => { try { onEvent(JSON.parse(m.data)); } catch (e) { console.error(e); } };
    es.onerror = () => onStatus('reconnecting');
    es.onopen = () => onStatus('open');
    streams[id] = es;
  }
  const routes = {
    create_session: (p) => post('/api/sessions', p),
    send_message: (p) => post('/api/sessions/' + p.session_id + '/messages', { text: p.text, plan_mode: p.plan_mode }),
    interrupt: (p) => post('/api/sessions/' + p.session_id + '/interrupt'),
    answer_ask: (p) => post('/api/sessions/' + p.session_id + '/ask/' + p.ask_id, { option_id: p.option_id, text: p.text }),
    decide_permission: (p) => post('/api/sessions/' + p.session_id + '/permissions/' + p.request_id, { decision: p.decision }),
    approve_plan: (p) => post('/api/sessions/' + p.session_id + '/plans/' + p.plan_id + '/approve'),
    kill_job: (p) => post('/api/sessions/' + p.session_id + '/jobs/' + p.job_id + '/kill'),
    set_permission: (p) => post('/api/sessions/' + p.session_id + '/settings', { permission: p.permission }),
    set_model: (p) => post('/api/sessions/' + p.session_id + '/settings', { model: p.model }),
    set_plan_mode: (p) => post('/api/sessions/' + p.session_id + '/settings', { plan_mode: p.plan_mode }),
    rename_session: (p) => post('/api/sessions/' + p.session_id + '/settings', { title: p.title }),
    delete_session: (p) => fetch(base + '/api/sessions/' + p.session_id, { method: 'DELETE' }),
    set_goal: (p) => post('/api/sessions/' + p.session_id + '/goal', p),
    compact: (p) => post('/api/sessions/' + p.session_id + '/compact'),
    clear: (p) => post('/api/sessions/' + p.session_id + '/clear')
  };
  return {
    kind: 'http',
    now: () => Date.now(),
    connect(ev, st) {
      onEvent = ev; onStatus = st;
      fetch(base + '/api/sessions').then(r => r.json()).then(list => {
        // 列表里的每个会话先用 session.created 占位，再按需打开它的 SSE 流
        list.forEach(m => onEvent(Object.assign({ type: 'session.created', session_id: m.id, ts: m.updated_ts || Date.now(), seq: 0 }, m)));
        list.forEach(m => open(m.id));
        onStatus('open');
      }).catch(() => onStatus('reconnecting'));
    },
    command(name, p) { return routes[name] ? routes[name](p) : Promise.reject(new Error('未知命令')); },
    simulateDisconnect() { }
  };
}
const params = new URLSearchParams(location.search);
const demo = HASH.demo || null;
const DEMO_MOCK_TARGET = { running: 'running', ask: 'ask', perm: 'perm', done: 'done', doneopen: 'done', plan: 'plan', plandone: 'plan_done', new: 'ask', settings: 'done', tree: 'running', job: 'running', palette: 'done', mention: 'done', empty: 'done', error: 'done', drawer: 'ask', permmenu: 'done', danger: 'done' };
const source = params.get('source') === 'http' ? HttpSource(params.get('base') || '') : window.OwlMockSource({ demo: demo ? (DEMO_MOCK_TARGET[demo] || demo) : null });
const now = () => source.now();
const cmd = (name, p) => source.command(name, Object.assign({ session_id: S.cur }, p || {})).catch(e => toast('操作失败：' + e.message));

// ---------------------------------------------------------------- 渲染：通用
function reconcile(parent, blocks) {
  const old = new Map();
  for (const n of [...parent.children]) { if (n.dataset && n.dataset.k) old.set(n.dataset.k, n); else n.remove(); }
  let i = 0;
  for (const b of blocks) {
    let n = old.get(b.k);
    if (!n || n._h !== b.h) {
      const tp = document.createElement('template'); tp.innerHTML = b.h.trim();
      const nn = tp.content.firstElementChild || document.createElement('div');
      nn.dataset.k = b.k; nn._h = b.h;
      if (n) n.replaceWith(nn);
      n = nn;
    }
    old.delete(b.k);
    const at = parent.children[i];
    if (at !== n) parent.insertBefore(n, at || null);
    i++;
  }
  old.forEach(n => n.remove());
}
function setHTML(el, h) { if (el._h !== h) { el.innerHTML = h; el._h = h; } }

let raf = 0;
function schedule() { if (!raf) raf = requestAnimationFrame(() => { raf = 0; render(); }); }
function render() {
  renderSide(); renderTop(); renderBanner(); renderDock(); renderThread(); renderOverlay(); tick();
  if (UI.stick) { const th = $('#thread'); th.scrollTop = th.scrollHeight; }
}

// ---------------------------------------------------------------- 侧栏
function renderSide() {
  const q = UI.q.trim().toLowerCase();
  const list = sortedSessions().filter(s => !q || s.title.toLowerCase().includes(q));
  const today = dayKey(now());
  const groups = [['今天', list.filter(s => dayKey(s.updated_ts) === today)], ['更早', list.filter(s => dayKey(s.updated_ts) !== today)]];
  let h = '';
  for (const [lbl, arr] of groups) {
    if (!arr.length) continue;
    h += '<div class="lbl">' + lbl + '</div><div class="seg">';
    for (const s of arr) {
      const run = isRunning(s), pend = pendingOf(s).length, lt = lastTurn(s);
      const runA = Object.values(s.agents).filter(a => a.status === 'running').length;
      let sub, lead;
      if (pend) { sub = '等你处理'; lead = '<span class="dotrun" style="background:var(--t);box-shadow:0 0 0 4px color-mix(in srgb,var(--t) 20%,transparent)"></span>'; }
      else if (run) { sub = '运行中' + (runA ? ' · ' + runA + ' 个子代理' : ''); lead = '<span class="dotrun"></span>'; }
      else if (lt && lt.status === 'error') { sub = '出错 · ' + (dayKey(s.updated_ts) === today ? hhmm(s.updated_ts) : mdDate(s.updated_ts)); lead = ic('error', '', 'color:var(--err)'); }
      else if (lt) { sub = (dayKey(s.updated_ts) === today ? hhmm(s.updated_ts) + ' 完成' : mdDate(s.updated_ts)); lead = ic(dayKey(s.updated_ts) === today ? 'check_circle' : 'chat_bubble'); }
      else { sub = '新会话 · ' + presetOf(s.preset).name; lead = ic('chat_bubble'); }
      h += '<button class="it' + (s.id === S.cur ? ' on' : '') + '" data-act="sel" data-id="' + esc(s.id) + '">' + lead + '<span class="tx"><b>' + esc(s.title) + '</b><small>' + esc(sub) + '</small></span></button>';
    }
    h += '</div>';
  }
  if (!list.length) h = '<div class="noresult">' + (q ? '没有匹配「' + esc(UI.q) + '」的会话' : '还没有会话') + '</div>';
  setHTML($('#slist'), h);
  const s = cur();
  setHTML($('#meModel'), esc(s ? s.model : SET.defModel));
}

// ---------------------------------------------------------------- 顶栏
function renderTop() {
  const s = cur();
  if (!s) { setHTML($('#top'), '<button class="ib menubtn" data-act="drawer" aria-label="菜单">' + ic('menu') + '</button><h2>OwlTide</h2>'); return; }
  const p = presetOf(s.preset);
  const nA = Object.keys(s.agents).length;
  setHTML($('#top'),
    '<button class="ib menubtn" data-act="drawer" aria-label="菜单">' + ic('menu') + '</button>' +
    '<h2 title="' + esc(s.title) + '">' + esc(s.title) + '</h2>' +
    '<span class="chip pri lock" title="预设在创建会话时选定，之后锁定；要换预设请新建会话">' + ic(p.icon) + '<span class="lbltx">' + esc(p.name) + '</span>' + ic('lock') + '</span>' +
    '<span class="sp"></span>' +
    '<button class="tbtn' + (UI.sheet === 'tree' ? ' on' : '') + '" data-act="tree" title="子代理树">' + ic('account_tree') + '<span class="lbltx">子代理树' + (nA ? ' · ' + nA : '') + '</span></button>' +
    '<button class="ib" data-act="more" aria-label="更多">' + ic('more_vert') + '</button>');
}
function renderBanner() {
  const b = $('#banner');
  if (S.conn === 'reconnecting') setHTML(b, '<div class="banner">' + ic('wifi_off') + '连接中断，正在重连…<span class="sp"></span>' + spinner() + '</div>');
  else setHTML(b, '');
}

// ---------------------------------------------------------------- 会话流
function itemVisible(s, it) {
  if (!UI.filter) return true;
  if (it.kind === 'msg' || it.kind === 'note') return false;
  return it.agent_id === UI.filter || (it.kind === 'agent' && it.id === UI.filter);
}
function finalOf(items) { for (let i = items.length - 1; i >= 0; i--) if (items[i].kind === 'msg' && items[i].final) return items[i]; return null; }
function groupBlocks(s, items, prefix) {
  const out = []; let rows = null;
  for (const it of items) {
    if (it.kind === 'tool') {
      if (!rows) { rows = { k: prefix + 'rg:' + it.id, list: [] }; out.push(rows); }
      rows.list.push(it); continue;
    }
    rows = null;
    out.push({ k: prefix + it.kind + ':' + it.id + (it.kind === 'error' || it.kind === 'note' ? ':' + s.turns.length : ''), h: itemHtml(s, it) });
  }
  return out.map(b => b.list ? { k: b.k, h: '<div class="rows">' + b.list.map(it => toolHtml(s, it)).join('') + '</div>' } : b);
}
function renderThread() {
  const th = $('#thread'), col = $('#col');
  const s = cur();
  const atBottom = th.scrollHeight - th.scrollTop - th.clientHeight < 120;
  if (!s) { reconcile(col, [{ k: 'none', h: '<div class="empty">' + shp('7-sided-cookie', '--p', 72, 'nightlight', '--onp', 38) + '<h3>没有会话</h3><p>新建一个会话开始。</p><button class="fill" data-act="newSession">' + ic('edit_square') + '新会话</button></div>' }]); return; }
  const blocks = [];
  if (!realTurns(s).length && !s.turns.length) blocks.push({ k: 'empty', h: emptyHtml(s) });
  if (UI.filter) {
    const a = s.agents[UI.filter];
    blocks.push({ k: 'filter', h: '<div class="filterbar">' + ic('filter_alt') + '只显示 <span class="chip">' + esc(a ? (ROLES[a.role] || {}).name || a.role : UI.filter) + '</span> 的步骤<span class="sp"></span><button class="txb" data-act="clearFilter">' + ic('close') + '清除</button></div>' });
  }
  for (const t of s.turns) {
    if (t.sys) { blocks.push(...groupBlocks(s, t.items.map(k => s.items[k]).filter(it => it && itemVisible(s, it)), t.id + ':')); continue; }
    blocks.push({ k: 'u:' + t.id, h: '<div class="um"><div class="av">符</div><div>' + (t.plan_mode ? '<span class="pm">' + ic('checklist') + '计划</span>' : '') + esc(t.text) + '</div></div>' });
    const items = t.items.map(k => s.items[k]).filter(it => it && itemVisible(s, it));
    if (t.status === 'running' || UI.filter) {
      blocks.push(...groupBlocks(s, items, t.id + ':'));
      if (t.status === 'running' && !UI.filter) {
        const last = items[items.length - 1];
        const streaming = last && last.kind === 'msg' && !last.done;
        if (!streaming && !pendingOf(s).length) blocks.push({ k: 'think:' + t.id, h: '<div class="thinking">' + spinner() + '<span>' + (Object.values(s.agents).some(a => a.status === 'running' && a.turn_id === t.id) ? '子代理工作中…' : '思考中…') + '</span></div>' });
      }
      continue;
    }
    const fin = finalOf(items);
    const sticky = t.status === 'error' ? items.filter(it => it.kind === 'error').slice(-1) : [];
    const folded = items.filter(it => it !== fin && !sticky.includes(it));
    if (folded.length) {
      const open = UI.folds.has(t.id);
      const nErr = folded.filter(x => x.kind === 'error').length;
      const lab = { done: '已完成', interrupted: '已中断', error: '出错' }[t.status] || '已结束';
      const icon = t.status === 'done' ? ic('check_circle', 'ok') : t.status === 'error' ? ic('error', 'bad') : ic('do_not_disturb_on', 'dim');
      blocks.push({ k: 'f:' + t.id, h: '<button class="fold' + (open ? ' open' : '') + '" data-act="fold" data-id="' + t.id + '" aria-expanded="' + open + '">' + icon + '<span>' + lab + ' · ' + (t.steps || 0) + ' 步 · ' + fmtLong(t.duration_ms || 0) + (nErr ? ' · <span class="bad">' + nErr + ' 个错误</span>' : '') + '</span>' + ic('chevron_right', 'chev') + '</button>' });
      if (open) blocks.push({ k: 'fb:' + t.id, h: '<div class="foldbody">' + groupBlocks(s, folded, 'x').map(b => b.h).join('') + '</div>' });
    }
    if (fin) blocks.push({ k: 'm:' + fin.id, h: itemHtml(s, fin) });
    sticky.forEach(e => blocks.push({ k: 'se:' + t.id, h: itemHtml(s, e).replace('class="err"', 'class="err fatal"') }));
    if (t.status === 'interrupted' && !fin) blocks.push({ k: 'int:' + t.id, h: '<div class="divider">已中断</div>' });
  }
  reconcile(col, blocks);
  if (atBottom || UI.forceBottom) { th.scrollTop = th.scrollHeight; UI.forceBottom = false; UI.stick = true; } else UI.stick = false;
}
function emptyHtml(s) {
  const p = presetOf(s.preset), pm = permOf(s.permission);
  const sugg = ['看看 secretscan 有没有误报', '跑一遍 go test -race，失败的给我总结', '/plan 起草 P2b M1 的任务书', '帮我 review 最近 3 个提交'];
  return '<div class="empty">' + shp('7-sided-cookie', '--p', 72, 'nightlight', '--onp', 38) +
    '<h3>从一个任务开始</h3><p>预设「' + esc(p.name) + '」· 权限「' + esc(pm.name) + '」· 工作区 <code>' + esc(s.workspace || '~') + '</code><br>' + esc(p.desc) + '</p>' +
    '<div class="sugg">' + sugg.map(x => '<button data-act="sugg" data-t="' + esc(x) + '">' + esc(x) + '</button>').join('') + '</div></div>';
}
function itemHtml(s, it) {
  switch (it.kind) {
    case 'msg': return '<div class="md' + (it.done ? '' : ' cursor') + '">' + md(it.text) + (it.interrupted ? '<p class="dim">（已中断）</p>' : '') + '</div>';
    case 'tool': return '<div class="rows">' + toolHtml(s, it) + '</div>';
    case 'agent': return agentHtml(s, s.agents[it.id]);
    case 'ask': return askHtml(it);
    case 'perm': return permHtml(it);
    case 'plan': return planHtml(it);
    case 'note': return '<div class="divider">' + esc(it.text) + '</div>';
    case 'error': {
      const a = it.agent_id && s.agents[it.agent_id];
      return '<div class="err" role="alert">' + ic('error') + '<div><b>' + esc(it.code) + '</b>' + esc(ERR_NAMES[it.code] || '') + (a ? ' · ' + esc(a.role) : '') + '<br>' + esc(it.message) + '</div></div>';
    }
  }
  return '';
}
function toolTarget(it) {
  const a = it.args || {}, r = it.result || {};
  let tg = '', extra = '';
  switch (it.tool) {
    case 'run_shell': case 'job_output': tg = a.command || a.job_id || ''; break;
    case 'edit': case 'write_file':
      tg = a.path || '';
      if (r.added != null) extra += '<span class="add">+' + r.added + '</span><span class="del">-' + (r.removed || 0) + '</span>';
      break;
    case 'read': tg = (a.path || '') + (a.start_line ? ':' + a.start_line + '-' + a.end_line : ''); break;
    case 'grep': tg = a.pattern || ''; break;
    case 'web_fetch': tg = hostOf(a.url || ''); break;
    default: tg = Object.values(a)[0] || '';
  }
  if (r.hits != null) extra += '<span class="' + (it.status === 'error' ? 'del' : 'meta') + '">' + r.hits + ' hits</span>';
  if (it.tool === 'run_shell' && r.exit_code) extra += '<span class="del">exit ' + r.exit_code + '</span>';
  if (it.status === 'denied') extra += '<span class="del">已拒绝</span>';
  if (it.status === 'interrupted') extra += '<span class="meta">已中断</span>';
  return { tg, extra };
}
function toolHtml(s, it) {
  const T = TOOLS[it.tool] || { icon: 'build', verb: it.tool };
  const k = 't:' + it.id, open = UI.expanded.has(k);
  const { tg, extra } = toolTarget(it);
  const a = it.agent_id && it.agent_id !== 'main' ? s.agents[it.agent_id] : null;
  const running = it.status === 'running';
  const fail = it.status === 'error' || it.status === 'denied';
  let h = '<button class="r' + (open ? ' open' : '') + (running ? ' now' : '') + (fail ? ' fail' : '') + '" data-act="row" data-k="' + k + '" aria-expanded="' + open + '">' +
    (running ? spinner() : ic(T.icon)) + '<span class="k">' + esc(T.verb) + '</span><span class="dot">·</span><span class="tg">' + esc(tg) + '</span>' + extra +
    '<span class="sp"></span>' + (a ? '<span class="who">' + esc(a.role) + '</span>' : '') +
    '<span class="meta"' + (running ? ' data-since="' + it.started_ts + '" data-fmt="short"' : '') + '>' + (running ? '' : fmtShort(it.duration_ms)) + '</span>' + ic('expand_more', 'chev') + '</button>';
  if (open) h += '<div class="rx">' + toolDetail(it) + '</div>';
  return h;
}
function toolDetail(it) {
  const a = it.args || {}, r = it.result || {};
  if (it.tool === 'run_shell' || it.tool === 'job_output') {
    const out = it.output.replace(/^\$ [^\n]*\n/, '').replace(/\n$/, '');
    return '<pre><span class="cmd">$ ' + esc(a.command || '') + '</span>' + (out ? '\n' + esc(out) : '\n<span class="dim">（无输出）</span>') + '</pre>' +
      '<div class="kv"><span>' + (it.status === 'running' ? '运行中' : 'exit ' + (r.exit_code != null ? r.exit_code : '—')) + '</span>' + (it.duration_ms ? '<span>' + fmtShort(it.duration_ms) + '</span>' : '') + '</div>';
  }
  if (it.tool === 'edit' || it.tool === 'write_file') {
    if (!r.diff) return '<div class="kv"><span>' + esc(a.path) + '</span></div>';
    return '<pre class="diff">' + r.diff.split('\n').map(l => '<span class="' + (l.startsWith('@@') ? 'h' : l.startsWith('+') ? 'a' : l.startsWith('-') ? 'd' : '') + '">' + esc(l || ' ') + '</span>').join('') + '</pre>';
  }
  if (it.tool === 'read') return '<div class="kv"><span>' + ic('description', '', 'font-size:15px') + ' ' + esc(a.path) + '</span><span>第 ' + a.start_line + '–' + a.end_line + ' 行</span>' + (r.lines ? '<span>' + r.lines + ' 行</span>' : '') + '</div>' + (it.output ? '<pre>' + esc(it.output.replace(/\n$/, '')) + '</pre>' : '');
  if (it.tool === 'grep') return '<div class="kv"><span>模式 <code>' + esc(a.pattern) + '</code></span>' + (a.glob ? '<span>范围 <code>' + esc(a.glob) + '</code></span>' : '') + '<span>' + (r.hits || 0) + ' 处</span></div>' + (it.output ? '<pre>' + esc(it.output.replace(/\n$/, '')) + '</pre>' : '');
  if (it.tool === 'web_fetch') return '<div class="kv"><span>' + ic('language', '', 'font-size:15px') + ' ' + esc(hostOf(a.url || '')) + '</span><span>只显示主机名</span></div>';
  return '<pre>' + esc(JSON.stringify(a, null, 2)) + '</pre>';
}
function agentHtml(s, a) {
  if (!a) return '';
  const R = ROLES[a.role] || ROLES.explore;
  const running = a.status === 'running';
  const tag = R.write ? '<span class="role">可写</span>' : '<span class="role ro">只读</span>';
  const kids = Object.values(s.agents).filter(x => x.parent_id === a.id);
  const steps = a.steps.slice(-3);
  const doneN = a.steps.filter(x => x.status === 'done').length;
  let body = '';
  if (running) {
    body += wave(Math.max(.06, a.progress), false);
    const curStep = [...a.steps].reverse().find(x => x.status === 'running');
    body += '<div class="kids">' + steps.map(x => '<span>' + (x.status === 'done' ? ic('check_circle', 'ok') : x.status === 'failed' ? ic('error', 'bad') : spinner()) + esc(x.text) + '</span>').join('') + '</div>';
    if (!curStep && !steps.length) body += '<div class="now">' + spinner() + '<span>启动中…</span></div>';
  } else {
    body += wave(1, true);
    body += '<div class="kids"><span>' + (a.status === 'done' ? ic('check_circle', 'ok') : a.status === 'interrupted' ? ic('do_not_disturb_on', 'dim') : ic('error', 'bad')) + esc(a.summary || a.status) + '</span>' + (a.steps.length ? '<span class="dim">' + doneN + '/' + a.steps.length + ' 步</span>' : '') + '</div>';
  }
  if (kids.length) body += '<div class="kids">' + kids.map(k => '<span>' + (k.status === 'running' ? spinner() : ic('check_circle', 'ok')) + esc(k.role) + ' · ' + esc(k.task) + '</span>').join('') + '</div>';
  return '<button class="subc" data-act="agentFilter" data-id="' + a.id + '" title="只看这个子代理的步骤">' +
    '<div class="hd">' + roleShape(a.role, 30) + '<b>' + esc(R.name) + '</b>' + tag + '<small>' + esc(a.task) + '</small>' +
    '<span class="meta"' + (running ? ' data-since="' + a.started_ts + '" data-fmt="clock"' : '') + '>' + (running ? '' : fmtClock((a.finished_ts || a.started_ts) - a.started_ts) + ' · ' + fmtTok(a.tokens) + ' tok') + '</span></div>' + body + '</button>';
}
function askHtml(it) {
  let h = '<div class="card ask" role="group" aria-label="OwlTide 的提问"><div class="hd">' + shp('puffy', '--t', 36, 'help', '--ont', 20) + '<div><b>OwlTide 想问你</b><small>ask_user · 这一步需要你决定才能继续</small></div></div>' +
    '<div class="q">' + md(it.question) + '</div>';
  if (!it.answered) {
    const sel = UI.askSel[it.id];
    h += '<div class="ft"><div class="bgp" role="radiogroup">' + it.options.map(o => '<button class="btn' + (sel === o.id ? ' sel' : '') + '" role="radio" aria-checked="' + (sel === o.id) + '" data-act="askPick" data-id="' + it.id + '" data-o="' + esc(o.id) + '">' + (sel === o.id ? ic('check') : '') + esc(o.label) + '</button>').join('') + '</div><span class="sp"></span>' +
      (it.allow_text && !UI.askText.has(it.id) ? '<button class="txb" data-act="askMore" data-id="' + it.id + '">' + ic('edit') + '补充说明</button>' : '') +
      '<button class="fill" data-act="askSend" data-id="' + it.id + '">' + ic('send', 'f') + '确定</button></div>';
    if (UI.askText.has(it.id)) h += '<textarea class="freetx" data-ask="' + it.id + '" rows="2" placeholder="补充说明，或直接写你的答案（会和上面的选项一起发送）"></textarea>';
  } else {
    const o = it.options.find(x => x.id === it.answer.option_id);
    h += '<div class="done-note">' + ic('check_circle') + '你的回答：' + esc(o ? o.label : '') + (o && it.answer.text ? ' · ' : '') + esc(it.answer.text || '') + '</div>';
  }
  return h + '</div>';
}
function permHtml(it) {
  const want = permOf(it.requested), have = permOf(it.current);
  let h = '<div class="card perm" role="group" aria-label="权限申请"><div class="hd">' + shp('soft-burst', '--warn', 36, 'shield', '--warnc', 20) +
    '<div><b>申请升级到 ' + esc(want.name) + '</b><small>' + esc(it.tool) + ' · 当前权限：' + esc(have.name) + '</small></div></div>' +
    '<div class="q">' + md(it.reason || '') + '</div>' + (it.command ? '<pre>$ ' + esc(it.command) + '</pre>' : '');
  if (!it.decision) {
    h += '<div class="ft"><button class="fill" data-act="perm" data-id="' + it.id + '" data-d="once">' + ic('check') + '仅本次</button>' +
      '<button class="ton" data-act="perm" data-id="' + it.id + '" data-d="session">' + ic('done_all') + '本会话</button><span class="sp"></span>' +
      '<button class="txb" data-act="perm" data-id="' + it.id + '" data-d="deny">' + ic('block') + '拒绝</button></div>';
  } else {
    h += '<div class="done-note">' + (it.decision === 'deny' ? ic('block') + '已拒绝' : ic('check_circle') + '已批准（' + (it.decision === 'session' ? '本会话' : '仅本次') + '）') + '</div>';
  }
  return h + '</div>';
}
function planHtml(it) {
  const n = it.steps.filter(x => x.status === 'done').length;
  const sub = { proposed: '计划模式 · 等你批准', approved: '执行中 · ' + n + '/' + it.steps.length, done: '已完成 · ' + it.steps.length + ' 步', superseded: '已修改，见下方新计划' }[it.status];
  let h = '<div class="card plan"' + (it.status === 'superseded' ? ' style="opacity:.6"' : '') + '><div class="hd">' + shp('9-sided-cookie', '--pc', 36, 'checklist', '--onpc', 20) +
    '<div><b>计划 · ' + esc(it.title) + (it.revision > 1 ? '（第 ' + it.revision + ' 版）' : '') + '</b><small>' + sub + '</small></div></div><ol>' +
    it.steps.map((x, i) => '<li class="' + (x.status === 'done' ? 'ok' : x.status === 'running' ? 'run' : '') + '"><span class="n">' + (x.status === 'done' ? ic('check', '', 'font-size:16px') : x.status === 'running' ? spinner() : x.status === 'failed' ? ic('close', '', 'font-size:16px') : i + 1) + '</span><span>' + md(x.text).replace(/^<p>|<\/p>$/g, '') + '</span></li>').join('') + '</ol>';
  if (it.status === 'proposed') h += '<div class="ft"><button class="fill" data-act="planApprove" data-id="' + it.id + '">' + ic('play_arrow', 'f') + '批准并执行</button><button class="ton" data-act="planRevise" data-id="' + it.id + '">' + ic('edit') + '修改</button></div>';
  return h + '</div>';
}

// ---------------------------------------------------------------- 底部：任务栏 / 输入框 / 统计
function renderDock() {
  const s = cur();
  $('#dock').classList.toggle('hide', !s);
  if (!s) return;
  // 任务栏
  const jobs = s.jobOrder.map(id => s.jobs[id]);
  const hasTask = s.goal || s.todos.length || jobs.length;
  let th = '';
  if (hasTask) {
    const open = UI.taskOpen == null ? !isPhone() : UI.taskOpen;
    const c = (st) => s.todos.filter(x => x.status === st).length;
    const runJobs = jobs.filter(j => j.status === 'running');
    th = '<div class="task"><div class="tr">' + ic('checklist') + '<b>任务</b>' +
      (s.todos.length && s.todos.every(x => x.status === 'done') ? '<span class="cnt ok">' + ic('check_circle', '', 'font-size:16px') + s.todos.length + ' 项全部完成</span>' :
      '<span class="cnt run"><i></i>' + c('in_progress') + ' 进行中</span><span class="cnt pend"><i></i>' + c('pending') + ' 待处理</span>' + (c('waiting_user') ? '<span class="cnt wait"><i></i>' + c('waiting_user') + ' 等你</span>' : '')) +
      '<span class="sp"></span>' + (!open && jobs.length ? (runJobs.length ? spinner() : ic('check_circle', 'ok', 'font-size:16px')) + '<span class="jsum">' + jobs.length + ' 个作业</span>' : '') +
      '<button class="ib" data-act="taskToggle" aria-label="' + (open ? '收起' : '展开') + '任务栏">' + ic(open ? 'expand_more' : 'expand_less') + '</button></div>';
    if (open) {
      if (s.goal) th += '<div class="tr goal' + (s.goal_status === 'paused' ? ' paused' : '') + '">' + ic('flag', '', 'color:var(--p)') + '<span class="gt" title="' + esc(s.goal) + '">' + (s.goal_status === 'paused' ? '已暂停 · ' : '') + esc(s.goal) + '</span>' +
        '<button class="ib" data-act="goalPause" aria-label="' + (s.goal_status === 'paused' ? '继续' : '暂停') + '目标">' + ic(s.goal_status === 'paused' ? 'play_arrow' : 'pause') + '</button><button class="ib" data-act="goalEdit" aria-label="编辑目标">' + ic('edit') + '</button></div>';
      if (jobs.length) th += '<div class="jobs">' + jobs.map(j => {
        const r = j.status === 'running';
        return '<div class="job" role="button" tabindex="0" data-act="jobOpen" data-id="' + j.id + '" title="查看输出">' + (r ? spinner() : j.status === 'done' ? ic('check_circle', 'ok') : j.status === 'killed' ? ic('cancel', 'dim') : ic('error', 'bad')) +
          '<b>' + esc(j.id) + '</b><span class="c">' + esc(j.command) + '</span><span class="meta"' + (r ? ' data-since="' + j.started_ts + '" data-fmt="clock"' : '') + '>' + (r ? '' : { done: '完成', failed: '失败 · exit ' + j.exit_code, killed: '已终止' }[j.status]) + '</span>' +
          (r ? '<button class="x" data-act="jobKill" data-id="' + j.id + '" aria-label="终止作业" title="终止">' + ic('close') + '</button>' : '<span style="width:4px"></span>') + '</div>';
      }).join('') + '</div>';
    }
    th += '</div>';
  }
  setHTML($('#task'), th);
  // 输入框的按钮行
  const pm = permOf(s.permission);
  const pend = pendingOf(s);
  setHTML($('#compChips'),
    '<button class="chip permc ' + (pm.danger ? 'danger' : s.permission === 'read-only' ? 'ro' : '') + '" data-act="permChip" title="权限：随时可改，之后的工具调用生效">' + ic(pm.icon) + '<span class="lbltx">' + esc(pm.name) + '</span></button>' +
    '<button class="chip planc' + (s.plan_mode ? ' on' : '') + '" data-act="planChip" title="计划模式（/plan）" aria-pressed="' + s.plan_mode + '">' + ic('checklist') + '<span class="lbltx">计划</span></button>' +
    '<button class="chip" data-act="modelChip" title="模型">' + ic('bolt') + '<span class="lbltx">' + esc(s.model) + '</span></button>');
  const running = isRunning(s);
  const ta = $('#input');
  const ph = pend.some(x => x.kind === 'ask') ? '回答上面的问题，或补充说明' : s.plan_mode ? '描述任务，OwlTide 先出计划给你批准' : '发消息，/ 调用命令，@ 文件或子代理';
  if (ta.placeholder !== ph) ta.placeholder = ph;
  const sb = $('#send');
  const wantStop = running && !ta.value.trim();
  sb.classList.toggle('stop', wantStop);
  setHTML(sb, wantStop ? ic('stop', 'f') : ic('arrow_upward'));
  sb.setAttribute('aria-label', wantStop ? '停止' : '发送');
  sb.disabled = !wantStop && !ta.value.trim();
  // 统计
  const st = s.stats;
  if (SET.showStats && st) {
    const pct = st.context_window ? st.context_used / st.context_window : 0;
    setHTML($('#stats'), '<span>' + ic('replay') + st.turns + ' 轮 · ' + st.steps + ' 步 · ' + st.tok_per_s + ' tok/s</span><span>' + ic('database') + fmtTok(st.tokens_total) + ' tok · 缓存命中 ' + st.cache_hit + '%</span><span title="' + fmtTok(st.context_used) + ' / ' + fmtTok(st.context_window) + '">' + ring(pct) + '上下文 ' + Math.round(pct * 100) + '%</span>');
  } else setHTML($('#stats'), '');
}

// ---------------------------------------------------------------- 浮层：对话框 / 侧边面板 / 底部面板
function renderOverlay() {
  const blocks = [];
  const s = cur();
  if (document.body.classList.contains('drawer')) blocks.push({ k: 'dscrim', h: '<div class="drawerscrim" data-act="drawer"></div>' });
  if (UI.sheet === 'tree' && s) blocks.push({ k: 'tree', h: treeHtml(s) });
  if (UI.sheet && UI.sheet.job && s) blocks.push({ k: 'job', h: jobSheetHtml(s, s.jobs[UI.sheet.job]) });
  if (UI.sheet === 'jobs' && s) blocks.push({ k: 'jobs', h: jobsSheetHtml(s) });
  if (UI.sheet && (UI.sheet.job || UI.sheet === 'jobs') && isPhone()) blocks.unshift({ k: 'sscrim', h: '<div class="scrim" data-act="closeSheet" style="z-index:44"></div>' });
  if (UI.dialog) blocks.push({ k: 'dlg', h: '<div class="scrim" data-act="dlgScrim"><div class="dlg' + (UI.dialog === 'new' || UI.dialog === 'settings' ? ' wide' : '') + '" role="dialog" aria-modal="true">' + dialogHtml() + '</div></div>' });
  reconcile($('#ov'), blocks);
  const tail = $('#ov .tail'); if (tail && UI.tailBottom !== false) tail.scrollTop = tail.scrollHeight;
}
function treeHtml(s) {
  const lt = lastTurn(s);
  const tot = s.stats ? s.stats.tokens_total : 0;
  const main = '<div class="tgrp"><button class="tnode' + (UI.filter === null ? '' : '') + '" data-act="clearFilter">' + roleShape('main', 34) + '<div class="tx"><b>主代理 <span class="role ro">' + esc(presetOf(s.preset).name) + '</span></b><small>' + esc(s.title) + '</small></div><div class="st">' + (isRunning(s) ? '运行中<br><span data-since="' + lt.started_ts + '" data-fmt="clock"></span>' : '空闲') + '<br>' + fmtTok(tot) + ' tok</div></button></div>';
  // 按轮次分组，最新的在上
  const byTurn = {};
  s.agentOrder.forEach(id => { const a = s.agents[id]; (byTurn[a.turn_id] = byTurn[a.turn_id] || []).push(a); });
  let kids = '';
  const rt = realTurns(s);
  [...rt].reverse().forEach((t, i) => {
    const arr = byTurn[t.id]; if (!arr) return;
    kids += '<div class="mhd">第 ' + (rt.length - i) + ' 轮 · ' + esc(t.text.slice(0, 22)) + (t.text.length > 22 ? '…' : '') + '</div><div class="tgrp">' + arr.map(a => {
      const R = ROLES[a.role] || ROLES.explore, r = a.status === 'running';
      return '<button class="tnode' + (UI.filter === a.id ? ' sel' : '') + '" data-act="agentFilter" data-id="' + a.id + '">' + roleShape(a.role, 30) +
        '<div class="tx"><b>' + esc(R.name) + (R.write ? ' <span class="role">可写</span>' : ' <span class="role ro">只读</span>') + '</b><small>' + esc(a.task) + '</small></div>' +
        '<div class="st">' + ({ running: '运行中', done: '完成', failed: '失败', interrupted: '已中断', budget_exhausted: '预算用尽' }[a.status] || a.status) + '<br>' +
        (r ? '<span data-since="' + a.started_ts + '" data-fmt="clock"></span>' : fmtClock((a.finished_ts || a.started_ts) - a.started_ts)) + ' · ' + fmtTok(a.tokens) + '</div></button>';
    }).join('') + '</div>';
  });
  return '<aside class="sheet right" role="dialog" aria-label="子代理树">' + (isPhone() ? '<div class="handle"></div>' : '') + '<div class="sh"><h4>子代理树</h4><button class="ib" data-act="closeSheet" aria-label="关闭">' + ic('close') + '</button></div>' +
    '<div class="sb">' + main + '<div class="tind">' + (kids || '<div class="noresult">这个会话还没有派出子代理</div>') + '</div><div class="note" style="margin-top:12px">' + ic('info') + '点一个子代理，会话里只显示它的步骤；再点一次或点主代理取消筛选。</div></div></aside>';
}
function jobSheetHtml(s, j) {
  if (!j) return '';
  const r = j.status === 'running';
  return '<section class="sheet bottom" role="dialog" aria-label="作业输出"><div class="handle"></div><div class="sh">' + (r ? spinner() : j.status === 'done' ? ic('check_circle', 'ok') : ic('error', 'bad')) +
    '<h4><span class="mono">' + esc(j.id) + '</span> · ' + esc(j.command) + '</h4>' + (r ? '<button class="txb" data-act="jobKill" data-id="' + j.id + '">' + ic('cancel') + '终止</button>' : '') + '<button class="ib" data-act="closeSheet" aria-label="关闭">' + ic('close') + '</button></div>' +
    '<div class="sb"><div class="kv" style="padding:0 8px 8px"><span>' + (r ? '运行中 <span data-since="' + j.started_ts + '" data-fmt="clock"></span>' : ({ done: '完成', failed: '失败', killed: '已终止' }[j.status] + (j.exit_code != null ? ' · exit ' + j.exit_code : '') + ' · ' + fmtClock(j.finished_ts - j.started_ts))) + '</span><span>已输出 ' + fmtTok(j.bytes) + 'B</span><span>服务端保留最近 1 MiB（环形缓冲），这里只显示末尾</span></div>' +
    '<pre class="tail">' + (esc(j.tail.replace(/\n$/, '')) || '<span class="dim">（还没有输出）</span>') + '</pre></div></section>';
}
function jobsSheetHtml(s) {
  const jobs = s.jobOrder.map(id => s.jobs[id]);
  return '<section class="sheet bottom" role="dialog" aria-label="后台作业"><div class="handle"></div><div class="sh"><h4>后台作业</h4><button class="ib" data-act="closeSheet" aria-label="关闭">' + ic('close') + '</button></div><div class="sb"><div class="tgrp">' +
    (jobs.length ? jobs.map(j => '<button class="tnode" data-act="jobOpen" data-id="' + j.id + '">' + (j.status === 'running' ? spinner() : j.status === 'done' ? ic('check_circle', 'ok') : ic('error', 'bad')) + '<div class="tx"><b class="mono">' + esc(j.id) + '</b><small class="mono">' + esc(j.command) + '</small></div><div class="st">' + esc({ running: '运行中', done: '完成', failed: '失败', killed: '已终止' }[j.status]) + '</div></button>').join('') : '<div class="noresult">没有后台作业</div>') +
    '</div></div></section>';
}
function segBtns(name, opts, val) {
  return '<div class="segbtn" role="radiogroup">' + opts.map(o => '<button class="' + (o.id === val ? 'sel' : '') + (o.danger ? ' danger' : '') + '" role="radio" aria-checked="' + (o.id === val) + '" data-act="' + name + '" data-v="' + o.id + '">' + (o.icon ? ic(o.icon) : '') + esc(o.name) + '</button>').join('') + '</div>';
}
function dialogHtml() {
  const F = UI.form;
  switch (UI.dialog) {
    case 'new':
      return '<h3>' + ic('edit_square') + '新会话</h3>' +
        '<label class="field"><span>名称</span><input data-f="title" value="' + esc(F.title) + '" placeholder="比如：修复 secretscan 误报" maxlength="60"></label>' +
        '<label class="field"><span>工作区路径（服务器上）</span><input data-f="workspace" class="mono" value="' + esc(F.workspace) + '" spellcheck="false"><span class="help">相对 owltide serve 所在机器的路径</span></label>' +
        '<div class="field"><span>预设 · 创建后锁定</span><div class="presets">' + PRESETS.map(p => '<button class="pcard' + (F.preset === p.id ? ' sel' : '') + '" data-act="fPreset" data-v="' + p.id + '">' + shp(p.id === 'router' ? '7-sided-cookie' : p.id === 'single' ? 'sunny' : '4-sided-cookie', F.preset === p.id ? '--p' : '--s4', 40, p.icon, F.preset === p.id ? '--onp' : '--onv', 22) + '<span class="tx"><b>' + esc(p.name) + (p.tag ? '<span class="tag">' + p.tag + '</span>' : '') + '</b><small>' + esc(p.desc) + '</small></span>' + (F.preset === p.id ? ic('check_circle', 'f') : '') + '</button>').join('') + '</div></div>' +
        '<div class="field"><span>权限 · 之后随时可改</span>' + segBtns('fPerm', PERMS, F.permission) + '<span class="help">' + esc(permOf(F.permission).desc) + '</span></div>' +
        (permOf(F.permission).danger ? '<div class="note" style="background:var(--warnc);color:var(--onwarnc)">' + ic('warning', '', 'color:var(--warn)') + '完全权限下，联网和工作区外写入都不再询问。只在你确定需要时使用。</div>' : '') +
        '<div class="acts"><button class="txb" data-act="dlgClose">取消</button><button class="fill" data-act="createSession">' + ic('add') + '创建</button></div>';
    case 'settings': {
      return '<h3>' + ic('settings') + '设置</h3>' +
        '<div class="sect">外观</div><div class="field"><span>主题</span>' + segBtns('setTheme', [{ id: 'system', name: '跟随系统', icon: 'contrast' }, { id: 'light', name: '浅色', icon: 'light_mode' }, { id: 'dark', name: '深色', icon: 'dark_mode' }], SET.theme) + '</div>' +
        '<div class="field"><span>密度</span>' + segBtns('setDensity', [{ id: 'comfortable', name: '舒适' }, { id: 'compact', name: '紧凑' }], SET.density) + '</div>' +
        '<button class="sw" data-act="toggleStats" role="switch" aria-checked="' + SET.showStats + '"><span class="tx" style="text-align:left">显示 token 统计<small>输入框下方的轮数、速度、缓存命中和上下文占用</small></span><span class="tog' + (SET.showStats ? ' on' : '') + '"></span></button>' +
        '<div class="sect">新会话默认值</div>' +
        '<label class="field"><span>模型</span><select data-set="defModel">' + MODELS.map(m => '<option value="' + m.id + '"' + (SET.defModel === m.id ? ' selected' : '') + '>' + m.id + ' · ' + m.desc + '</option>').join('') + '</select></label>' +
        '<label class="field"><span>预设</span><select data-set="defPreset">' + PRESETS.map(m => '<option value="' + m.id + '"' + (SET.defPreset === m.id ? ' selected' : '') + '>' + m.name + '</option>').join('') + '</select></label>' +
        '<label class="field"><span>权限</span><select data-set="defPerm">' + PERMS.map(m => '<option value="' + m.id + '"' + (SET.defPerm === m.id ? ' selected' : '') + '>' + m.name + '</option>').join('') + '</select></label>' +
        '<div class="note">' + ic('key') + '<span>API key 只保存在服务器的 <code>~/.config/owltide/env</code>，网页界面不读取、不显示，也不能修改。</span></div>' +
        '<div class="sect">关于</div><div class="note">' + ic('info') + '<span>OwlTide Web UI 原型 v0.1 · 数据源：' + (source.kind === 'mock' ? '模拟数据（mock.js）' : 'owltide serve') + '<br>正式版由 <code>owltide serve</code> 通过 go:embed 提供，只监听 127.0.0.1，经 SSH 隧道访问。</span></div>' +
        '<div class="acts"><button class="txb" data-act="simDisconnect">' + ic('wifi_off') + '模拟断线 5 秒</button><span class="sp"></span><button class="fill" data-act="dlgClose">完成</button></div>';
    }
    case 'rename':
      return '<h3>' + ic('drive_file_rename_outline') + '重命名会话</h3><label class="field"><span>名称</span><input data-f="title" value="' + esc(F.title) + '" maxlength="60"></label><div class="acts"><button class="txb" data-act="dlgClose">取消</button><button class="fill" data-act="doRename">保存</button></div>';
    case 'goal':
      return '<h3>' + ic('flag') + '编辑目标</h3><label class="field"><span>目标</span><input data-f="goal" value="' + esc(F.goal) + '" maxlength="120"></label><p style="font-size:13px">目标会在每轮开头复述给模型，用来防止跑偏。</p><div class="acts"><button class="txb" data-act="dlgClose">取消</button><button class="fill" data-act="doGoal">保存</button></div>';
    case 'confirm': {
      const c = UI.confirm || {};
      return '<h3>' + ic(c.icon || 'help', '', c.danger ? 'color:var(--warn)' : '') + esc(c.title) + '</h3><p>' + c.text + '</p><div class="acts"><button class="txb" data-act="dlgClose">取消</button><button class="fill" data-act="confirmOk"' + (c.danger ? ' style="background:var(--warn);color:var(--warnc)"' : '') + '>' + esc(c.ok || '确定') + '</button></div>';
    }
  }
  return '';
}

// ---------------------------------------------------------------- 菜单
let menuEl = null;
function closeMenu() { if (menuEl) { menuEl.remove(); menuEl = null; } }
function openMenu(anchor, items, onPick) {
  closeMenu();
  menuEl = document.createElement('div'); menuEl.className = 'menu'; menuEl.setAttribute('role', 'menu');
  menuEl.innerHTML = items.map((it, i) => it.hd ? '<div class="mhd">' + esc(it.hd) + '</div>' : '<button class="mi ' + (it.cls || '') + (it.sel ? ' sel' : '') + '" role="menuitem" data-i="' + i + '">' + (it.icon ? ic(it.icon) : '') + '<span class="tx">' + esc(it.label) + (it.desc ? '<small>' + esc(it.desc) + '</small>' : '') + '</span>' + (it.sel ? ic('check') : '') + '</button>').join('');
  document.body.appendChild(menuEl);
  const r = anchor.getBoundingClientRect(), m = menuEl.getBoundingClientRect();
  let x = Math.min(r.left, window.innerWidth - m.width - 8), y = r.bottom + 6;
  if (y + m.height > window.innerHeight - 8) y = Math.max(8, r.top - m.height - 6);
  menuEl.style.left = Math.max(8, x) + 'px'; menuEl.style.top = y + 'px';
  menuEl.addEventListener('click', (e) => { const b = e.target.closest('.mi'); if (!b) return; e.stopPropagation(); const it = items[+b.dataset.i]; closeMenu(); onPick(it); });
  const f = menuEl.querySelector('.mi'); f && f.focus();
}
function toast(msg) {
  const t = document.createElement('div'); t.className = 'toast'; t.setAttribute('role', 'status'); t.textContent = msg;
  document.body.appendChild(t); setTimeout(() => t.remove(), 2600);
}

// ---------------------------------------------------------------- 操作
function select(id) {
  S.cur = id; UI.filter = null; UI.sheet = UI.sheet === 'tree' ? 'tree' : null; UI.forceBottom = true;
  document.body.classList.remove('drawer');
  schedule();
}
function setPermission(p) {
  const go = () => cmd('set_permission', { permission: p }).then(() => toast('权限已切到「' + permOf(p).name + '」，之后的工具调用生效'));
  if (permOf(p).danger) {
    UI.confirm = { title: '切换到完全权限？', icon: 'warning', danger: true, ok: '切换', text: '完全权限下，OwlTide 联网、写工作区外的文件、运行任意命令都<b>不再询问</b>。只影响之后的工具调用，随时可以切回。', then: go };
    UI.dialog = 'confirm'; schedule();
  } else go();
}
function runSlash(c) {
  const s = cur(); if (!s) return;
  if (c === '/plan') { cmd('set_plan_mode', { plan_mode: !s.plan_mode }).then(() => toast(!s.plan_mode ? '计划模式已关闭' : '计划模式已开启：下一条消息会先出计划')); }
  else if (c === '/compact') cmd('compact');
  else if (c === '/clear') cmd('clear');
  else if (c === '/jobs') { UI.sheet = 'jobs'; schedule(); }
  else if (c === '/model') modelMenu($('#compChips [data-act=modelChip]') || $('#send'));
}
function modelMenu(anchor) {
  const s = cur();
  openMenu(anchor, [{ hd: '模型' }].concat(MODELS.map(m => ({ label: m.id, desc: m.desc, icon: 'memory', sel: s.model === m.id, v: m.id }))), (it) => cmd('set_model', { model: it.v }));
}
function send() {
  const ta = $('#input'), s = cur(); if (!s) return;
  const text = ta.value.trim();
  if (!text) { if (isRunning(s)) cmd('interrupt'); return; }
  closePal();
  const sc = COMMANDS.find(c => c.cmd === text);
  ta.value = ''; autosize();
  if (sc) { runSlash(sc.cmd); schedule(); return; }
  const pendAsk = pendingOf(s).find(x => x.kind === 'ask');
  if (pendAsk) { cmd('answer_ask', { ask_id: pendAsk.id, option_id: null, text }); }
  else cmd('send_message', { text, plan_mode: s.plan_mode });
  UI.forceBottom = true; schedule();
}

const ACT = {
  sel: (el) => select(el.dataset.id),
  drawer: () => { document.body.classList.toggle('drawer'); schedule(); },
  newSession: () => { UI.form = { title: '', workspace: '~/code/owltide', preset: SET.defPreset, permission: SET.defPerm }; UI.dialog = 'new'; document.body.classList.remove('drawer'); schedule(); setTimeout(() => { const i = $('#ov input[data-f=title]'); i && i.focus(); }, 30); },
  settings: () => { UI.dialog = 'settings'; document.body.classList.remove('drawer'); schedule(); },
  tree: () => { UI.sheet = UI.sheet === 'tree' ? null : 'tree'; schedule(); },
  closeSheet: () => { UI.sheet = null; schedule(); },
  more: (el) => {
    const s = cur(); if (!s) return;
    openMenu(el, [
      { label: '重命名', icon: 'drive_file_rename_outline', v: 'rename' },
      { label: '导出事件 JSON', icon: 'download', desc: s.events.length + ' 条事件', v: 'export' },
      { label: '后台作业', icon: 'terminal', v: 'jobs' },
      { label: '删除会话', icon: 'delete', cls: 'danger', v: 'delete' }
    ], (it) => {
      if (it.v === 'rename') { UI.form = { title: s.title }; UI.dialog = 'rename'; schedule(); }
      if (it.v === 'jobs') { UI.sheet = 'jobs'; schedule(); }
      if (it.v === 'export') {
        const blob = new Blob([JSON.stringify({ session_id: s.id, title: s.title, exported_ts: now(), events: s.events }, null, 2)], { type: 'application/json' });
        const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'owltide-' + s.id + '-events.json'; document.body.appendChild(a); a.click(); a.remove();
        setTimeout(() => URL.revokeObjectURL(a.href), 2000); toast('已导出 ' + s.events.length + ' 条事件');
      }
      if (it.v === 'delete') { UI.confirm = { title: '删除「' + s.title + '」？', icon: 'delete', danger: true, ok: '删除', text: '会话记录会从服务器上删除，无法恢复。正在运行的轮次会先被中断。', then: () => cmd('delete_session') }; UI.dialog = 'confirm'; schedule(); }
    });
  },
  row: (el) => { const k = el.dataset.k; UI.expanded.has(k) ? UI.expanded.delete(k) : UI.expanded.add(k); schedule(); },
  fold: (el) => { const id = el.dataset.id; UI.folds.has(id) ? UI.folds.delete(id) : UI.folds.add(id); schedule(); },
  agentFilter: (el) => { const id = el.dataset.id; UI.filter = UI.filter === id ? null : id; if (isPhone()) UI.sheet = null; UI.forceBottom = true; schedule(); },
  clearFilter: () => { UI.filter = null; schedule(); },
  askPick: (el) => { UI.askSel[el.dataset.id] = el.dataset.o; schedule(); },
  askMore: (el) => { UI.askText.add(el.dataset.id); schedule(); setTimeout(() => { const t = $('textarea[data-ask="' + el.dataset.id + '"]'); t && t.focus(); }, 30); },
  askSend: (el) => {
    const id = el.dataset.id, t = $('textarea[data-ask="' + id + '"]');
    const text = t ? t.value.trim() : '';
    if (!UI.askSel[id] && !text) { toast('先选一个选项，或写下你的答案'); return; }
    cmd('answer_ask', { ask_id: id, option_id: UI.askSel[id] || null, text });
  },
  perm: (el) => cmd('decide_permission', { request_id: el.dataset.id, decision: el.dataset.d }),
  planApprove: (el) => cmd('approve_plan', { plan_id: el.dataset.id }),
  planRevise: () => {
    const s = cur(); if (s && !s.plan_mode) cmd('set_plan_mode', { plan_mode: true });
    const ta = $('#input'); ta.value = '修改计划：'; autosize(); ta.focus(); ta.setSelectionRange(ta.value.length, ta.value.length); schedule();
  },
  taskToggle: () => { UI.taskOpen = !(UI.taskOpen == null ? !isPhone() : UI.taskOpen); schedule(); },
  goalPause: () => { const s = cur(); cmd('set_goal', { status: s.goal_status === 'paused' ? 'running' : 'paused' }); },
  goalEdit: () => { UI.form = { goal: cur().goal || '' }; UI.dialog = 'goal'; schedule(); },
  jobOpen: (el) => { UI.sheet = { job: el.dataset.id }; UI.tailBottom = true; schedule(); },
  jobKill: (el, e) => { e.stopPropagation(); cmd('kill_job', { job_id: el.dataset.id }); toast('已发送终止信号：' + el.dataset.id); },
  permChip: (el) => { const s = cur(); openMenu(el, [{ hd: '权限 · 对之后的工具调用生效' }].concat(PERMS.map(p => ({ label: p.name, desc: p.desc, icon: p.icon, sel: s.permission === p.id, v: p.id, cls: p.danger ? 'warn' : '' }))), (it) => { if (it.v !== s.permission) setPermission(it.v); }); },
  planChip: () => runSlash('/plan'),
  modelChip: (el) => modelMenu(el),
  send: () => send(),
  sugg: (el) => { const ta = $('#input'); ta.value = el.dataset.t; autosize(); ta.focus(); onInput(); schedule(); },
  dlgClose: () => { UI.dialog = null; schedule(); },
  dlgScrim: (el, e) => { if (e.target === el) { UI.dialog = null; schedule(); } },
  fPreset: (el) => { UI.form.preset = el.dataset.v; schedule(); },
  fPerm: (el) => { UI.form.permission = el.dataset.v; schedule(); },
  createSession: () => {
    const F = UI.form;
    source.command('create_session', { title: (F.title || '').trim() || '新会话', workspace: F.workspace, preset: F.preset, permission: F.permission, model: SET.defModel })
      .then(r => { UI.dialog = null; if (r && r.session_id) select(r.session_id); setTimeout(() => $('#input').focus(), 50); });
  },
  doRename: () => { const t = (UI.form.title || '').trim(); if (t) cmd('rename_session', { title: t }); UI.dialog = null; schedule(); },
  doGoal: () => { cmd('set_goal', { goal: (UI.form.goal || '').trim() }); UI.dialog = null; schedule(); },
  confirmOk: () => { const c = UI.confirm; UI.dialog = null; UI.confirm = null; schedule(); c && c.then && c.then(); },
  setTheme: (el) => { SET.theme = el.dataset.v; delete HASH.theme; saveSettings(); applyTheme(); schedule(); },
  setDensity: (el) => { SET.density = el.dataset.v; saveSettings(); applyTheme(); schedule(); },
  toggleStats: () => { SET.showStats = !SET.showStats; saveSettings(); schedule(); },
  simDisconnect: () => { UI.dialog = null; source.simulateDisconnect(5000); schedule(); }
};
document.addEventListener('click', (e) => {
  if (menuEl && !menuEl.contains(e.target)) closeMenu();
  if (UI.pal && !e.target.closest('.comp')) closePal();
  const el = e.target.closest('[data-act]');
  if (!el || (menuEl && menuEl.contains(el))) return;
  const f = ACT[el.dataset.act]; if (f) f(el, e);
});
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    if (menuEl) return closeMenu();
    if (UI.pal) return closePal();
    if (UI.dialog) { UI.dialog = null; return schedule(); }
    if (UI.sheet) { UI.sheet = null; return schedule(); }
    if (document.body.classList.contains('drawer')) { document.body.classList.remove('drawer'); return schedule(); }
  }
  if ((e.key === 'Enter' || e.key === ' ') && e.target.matches('.job[role=button]')) { e.preventDefault(); e.target.click(); }
});
document.addEventListener('input', (e) => {
  const t = e.target;
  if (t.dataset.f) UI.form[t.dataset.f] = t.value;
  if (t.id === 'q') { UI.q = t.value; renderSide(); }
  if (t.matches('.freetx')) { t.style.height = 'auto'; t.style.height = t.scrollHeight + 'px'; }
});
document.addEventListener('change', (e) => { const t = e.target; if (t.dataset.set) { SET[t.dataset.set] = t.value; saveSettings(); } });
document.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && e.target.matches('.dlg input')) { const b = $('#ov .dlg .acts .fill'); b && b.click(); }
});

// ---------------------------------------------------------------- 输入框：自适应高度 / 命令面板 / @ 提及
function autosize() { const ta = $('#input'); ta.style.height = 'auto'; ta.style.height = Math.min(200, ta.scrollHeight) + 'px'; }
function closePal() { UI.pal = null; const p = $('#pal'); p.classList.add('hide'); p.innerHTML = ''; }
function onInput() {
  autosize();
  const ta = $('#input'), v = ta.value, pos = ta.selectionStart;
  let pal = null;
  if (/^\/\S*$/.test(v)) {
    const q = v.toLowerCase();
    const items = COMMANDS.filter(c => c.cmd.startsWith(q)).map(c => ({ icon: c.icon, label: c.cmd, desc: c.desc, ins: c.cmd, kind: 'cmd' }));
    if (items.length) pal = { items, idx: 0, from: 0, to: v.length, hd: '命令' };
  } else {
    const m = /(^|\s)@([\w./-]*)$/.exec(v.slice(0, pos));
    if (m) {
      const q = m[2].toLowerCase();
      const s = cur();
      const agents = Object.keys(ROLES).filter(r => r !== 'main' && (!s || s.preset === 'router' || r === 'explore')).filter(r => r.includes(q)).map(r => ({ icon: ROLES[r].icon, label: '@' + r, desc: (ROLES[r].write ? '可写' : '只读') + '子代理', ins: '@' + r + ' ' }));
      const files = MENTION_FILES.filter(f => f.toLowerCase().includes(q)).slice(0, 6).map(f => ({ icon: 'description', label: f, desc: '文件', ins: '@' + f + ' ' }));
      const items = agents.concat(files);
      if (items.length) pal = { items, idx: 0, from: pos - m[2].length - 1, to: pos, hd: '提及文件或子代理' };
    }
  }
  UI.pal = pal;
  const p = $('#pal');
  if (!pal) { p.classList.add('hide'); p.innerHTML = ''; }
  else { p.classList.remove('hide'); drawPal(); }
  schedule();
}
function drawPal() {
  const p = $('#pal'), pal = UI.pal;
  p.innerHTML = '<div class="mhd">' + esc(pal.hd) + '</div>' + pal.items.map((it, i) => '<button class="mi' + (i === pal.idx ? ' act' : '') + '" data-pi="' + i + '" role="option" aria-selected="' + (i === pal.idx) + '">' + ic(it.icon) + '<span class="tx"><span class="' + (it.kind === 'cmd' ? 'kbd' : '') + '">' + esc(it.label) + '</span><small>' + esc(it.desc) + '</small></span></button>').join('');
}
function pickPal(i) {
  const pal = UI.pal, it = pal.items[i], ta = $('#input');
  if (it.kind === 'cmd') { ta.value = ''; closePal(); autosize(); runSlash(it.ins); schedule(); return; }
  ta.value = ta.value.slice(0, pal.from) + it.ins + ta.value.slice(pal.to);
  const c = pal.from + it.ins.length; closePal(); ta.focus(); ta.setSelectionRange(c, c); autosize(); schedule();
}
function initComposer() {
  const ta = $('#input');
  ta.addEventListener('input', onInput);
  ta.addEventListener('keydown', (e) => {
    if (e.isComposing || e.keyCode === 229) return; // 中文输入法组字中
    if (UI.pal) {
      if (e.key === 'ArrowDown') { e.preventDefault(); UI.pal.idx = (UI.pal.idx + 1) % UI.pal.items.length; drawPal(); return; }
      if (e.key === 'ArrowUp') { e.preventDefault(); UI.pal.idx = (UI.pal.idx - 1 + UI.pal.items.length) % UI.pal.items.length; drawPal(); return; }
      if (e.key === 'Enter' || e.key === 'Tab') { e.preventDefault(); pickPal(UI.pal.idx); return; }
    }
    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(); }
  });
  $('#pal').addEventListener('mousedown', (e) => { const b = e.target.closest('[data-pi]'); if (b) { e.preventDefault(); pickPal(+b.dataset.pi); } });
}

// ---------------------------------------------------------------- 计时
function tick() {
  const n = now();
  document.querySelectorAll('[data-since]').forEach(el => {
    const ms = n - (+el.dataset.since);
    const v = el.dataset.fmt === 'short' ? fmtShort(Math.max(0, ms)) : fmtClock(ms);
    if (el.textContent !== v) el.textContent = v;
  });
}
setInterval(tick, 1000);
window.addEventListener('resize', () => { schedule(); if (menuEl) closeMenu(); });

// ---------------------------------------------------------------- 启动
function onEvent(ev) {
  apply(ev);
  if (!S.cur && ev.type === 'session.created') S.cur = ev.session_id;
  schedule();
}
function onStatus(st) { S.conn = st; schedule(); }
initComposer();
$('#thread').addEventListener('scroll', () => { const th = $('#thread'); UI.stick = th.scrollHeight - th.scrollTop - th.clientHeight < 40; }, { passive: true });
if (document.fonts && document.fonts.ready) document.fonts.ready.then(() => { if (UI.stick !== false) { const th = $('#thread'); th.scrollTop = th.scrollHeight; } });
document.querySelectorAll('[data-ic]').forEach(el => { const cp = ICONS[el.dataset.ic]; if (cp != null) el.innerHTML = '&#x' + cp.toString(16) + ';'; el.setAttribute('aria-hidden', 'true'); });
$('#brandShape').outerHTML = roleShape('main', 30);
$('#q').placeholder = '搜索会话';
source.connect(onEvent, onStatus);
if (source.kind === 'mock' && !demo) S.cur = 's_secret';

// 演示状态：#demo=<state>（截图用，固定时间）。见 README。
function applyDemo() {
  if (!demo) return;
  const pick = { plan: 's_plan', plandone: 's_plan', error: 's_err' };
  S.cur = S.sessions.has(pick[demo]) ? pick[demo] : 's_secret';
  UI.forceBottom = true;
  switch (demo) {
    case 'doneopen': { const s = cur(); const t = s.turns[s.turns.length - 1]; UI.folds.add(t.id); const ed = Object.values(s.items).find(x => x.kind === 'tool' && x.tool === 'edit' && s.turnMap[t.id].items.includes('t:' + x.id)); if (ed) UI.expanded.add('t:' + ed.id); break; }
    case 'running': { const s = cur(); const sh = Object.values(s.items).filter(x => x.kind === 'tool' && x.tool === 'run_shell').pop(); if (sh) UI.expanded.add('t:' + sh.id); break; }
    case 'new': ACT.newSession(); UI.form.title = '给 owltide serve 加只读 API'; break;
    case 'settings': UI.dialog = 'settings'; break;
    case 'tree': UI.sheet = 'tree'; break;
    case 'job': UI.sheet = { job: 'job_2' }; break;
    case 'palette': case 'mention': { const ta = $('#input'); ta.value = demo === 'palette' ? '/' : '看一下 @core/'; ta.focus(); ta.setSelectionRange(ta.value.length, ta.value.length); onInput(); break; }
    case 'empty': source.command('create_session', { title: '给 owltide serve 加只读 API', preset: 'router', permission: 'workspace-write', workspace: '~/code/owltide' }).then(r => select(r.session_id)); break;
    case 'error': { S.conn = 'reconnecting'; const s = cur(); if (s && s.turns[0]) UI.folds.add(s.turns[0].id); break; }
    case 'drawer': document.body.classList.add('drawer'); break;
    case 'permmenu': setTimeout(() => ACT.permChip($('#compChips [data-act=permChip]')), 60); break;
    case 'danger': setPermission('danger-full-access'); break;
  }
  if (HASH.filter) UI.filter = HASH.filter;
  schedule();
}
setTimeout(applyDemo, 30);
schedule();
})();
