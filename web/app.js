'use strict';

const zh = navigator.language.toLowerCase().startsWith('zh');
const labels = zh ? {
  title: '额度概览', account: '账号', fiveHour: '5 小时剩余', weekly: '每周剩余',
  refresh: '全部刷新', refreshing: '刷新中', waiting: '正在读取额度…',
  online: '本地服务已连接', offline: '本地服务已断开', connecting: '正在连接',
  count: n => n + ' 个账号', checked: time => '上次刷新 ' + time,
  defaultName: '默认账号', unknown: '未提供',
  add: '添加账号', alias: '账号别名', signIn: '前往登录', cancel: '取消',
  help: '为新账号起个名字，然后在打开的 ChatGPT 页面中选择要添加的账号。',
  pending: '等待登录…', waitingLogin: '请在浏览器完成登录，成功后面板会自动刷新。',
  invalidName: '请使用 1–32 个字母、汉字、数字、短横线或下划线，避开 Windows 保留名。',
  duplicate: '这个别名已被占用，请换一个。', busy: '已有登录正在进行，请完成后再试。',
  loginTimeout: '登录超时，请重试。', loginFailed: '添加失败，请检查命令行窗口的提示后重试。',
  reset: time => '距重置 ' + time, day: n => n + ' 天 ', due: '已到重置时间，请刷新', noReset: '暂无重置时间',
  missingCLI: '未找到 Codex CLI。请安装后重新打开 EasyCodexMonitor。',
  profiles: '无法读取其他账号的目录，请检查本机文件夹权限。',
  login: cmd => '请在命令行窗口输入 ' + cmd + '，登录后刷新。',
  timeout: '读取超时，请稍后刷新。',
  unsupported: '此登录方式不支持额度查询，请使用 ChatGPT 登录。',
  unavailable: 'Codex 未返回这两个时段的额度。',
  failed: '读取失败，请检查网络或 Codex 登录状态后刷新。',
  disconnected: '无法连接本地服务。请确认命令行窗口仍在运行，或重新打开程序。',
  stale: '下方保留上次刷新的结果。'
} : {
  title: 'Quota overview', account: 'Account', fiveHour: '5-hour remaining', weekly: 'Weekly remaining',
  refresh: 'Refresh all', refreshing: 'Refreshing', waiting: 'Checking quotas…',
  online: 'Local server connected', offline: 'Local server offline', connecting: 'Connecting',
  count: n => n + (n === 1 ? ' account' : ' accounts'), checked: time => 'Updated ' + time,
  defaultName: 'Default account', unknown: 'Unavailable',
  add: 'Add account', alias: 'Account name', signIn: 'Sign in', cancel: 'Cancel',
  help: 'Name this account, then select the account to add on the ChatGPT sign-in page.',
  pending: 'Signing in…', waitingLogin: 'Finish signing in through your browser. The dashboard will refresh automatically.',
  invalidName: 'Use 1–32 letters, digits, hyphens or underscores. Avoid Windows reserved names.',
  duplicate: 'That name is taken. Choose another.', busy: 'Finish the current sign-in first.',
  loginTimeout: 'Sign-in timed out. Try again.', loginFailed: 'Could not add account. Check the console and try again.',
  reset: time => 'Resets in ' + time, day: n => n + 'd ', due: 'Reset due. Refresh to check.', noReset: 'Reset time unavailable',
  missingCLI: 'Codex CLI was not found. Install it and reopen EasyCodexMonitor.',
  profiles: 'Could not read other profiles. Check the local folder permissions.',
  login: cmd => 'Type ' + cmd + ' in the console, sign in, then refresh.',
  timeout: 'Request timed out. Refresh to try again.',
  unsupported: 'This login cannot report quotas. Sign in with ChatGPT.',
  unavailable: 'Codex did not return either quota window.',
  failed: 'Check your connection and Codex login, then refresh.',
  disconnected: 'Cannot reach the local server. Check the console or reopen the app.',
  stale: 'Showing the last refresh below.'
};

const byId = id => document.getElementById(id);
document.documentElement.lang = zh ? 'zh-CN' : 'en';
for (const id of ['title', 'account', 'fiveHour', 'weekly']) {
  byId(id).textContent = labels[id];
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function identity(account, index) {
  const cell = element('th', 'identity');
  cell.scope = 'row';
  const name = account.name || labels.defaultName;
  const letter = Array.from(account.name || account.email || name)[0].toUpperCase();
  const avatar = element('span', 'avatar color-' + (index % 5), letter);
  avatar.setAttribute('aria-hidden', 'true');
  const info = element('div', 'info');
  info.append(element('strong', 'name', name));
  if (account.email) info.append(element('span', 'email', account.email));
  cell.append(avatar, info);
  return cell;
}

function tick() {
  const now = Math.floor(Date.now() / 1000);
  for (const timer of document.querySelectorAll('time[data-reset]')) {
    const left = Number(timer.dataset.reset) - now;
    if (left <= 0) {
      timer.textContent = labels.due;
      timer.classList.add('due');
      timer.removeAttribute('data-reset');
      continue;
    }
    const days = Math.floor(left / 86400);
    const clock = [Math.floor(left / 3600) % 24, Math.floor(left / 60) % 60, left % 60]
      .map(part => String(part).padStart(2, '0')).join(':');
    timer.textContent = labels.reset((days ? labels.day(days) : '') + clock);
  }
}

function quota(key, value, resetsAt) {
  const cell = element('td', key);
  cell.append(element('span', 'mobile-label', labels[key]));
  if (!Number.isFinite(value)) {
    const missing = element('span', 'missing', '—');
    missing.setAttribute('aria-label', labels.unknown);
    cell.append(missing);
    return cell;
  }
  const meter = element('div', 'meter');
  const track = element('div', 'track');
  const fill = element('div', 'fill');
  fill.style.width = value + '%';
  track.append(fill);
  const number = element('span', 'number', String(Math.round(value * 10) / 10));
  number.append(element('span', 'unit', '%'));
  if (value <= 10) meter.classList.add('low');
  meter.append(track, number);
  const detail = element('div', 'detail');
  const resetDate = new Date(resetsAt * 1000);
  const timer = element('time', 'timer', labels.noReset);
  if (resetsAt > 0 && Number.isFinite(resetDate.getTime())) {
    timer.dataset.reset = resetsAt;
    timer.dateTime = resetDate.toISOString();
    timer.title = resetDate.toLocaleString();
  }
  detail.append(meter, timer);
  cell.append(detail);
  return cell;
}

function row(account, index) {
  const tr = document.createElement('tr');
  tr.append(identity(account, index));
  if (account.error) {
    const command = ('login ' + account.name).trim();
    const message = account.error === 'login' ? labels.login(command) : labels[account.error];
    const cell = element('td', 'issue', message || labels.failed);
    cell.colSpan = 2;
    tr.append(cell);
  } else {
    tr.append(quota('fiveHour', account.fiveHour, account.fiveHourResetsAt),
      quota('weekly', account.weekly, account.weeklyResetsAt));
  }
  return tr;
}

function notify(message) {
  byId('notice').textContent = message || '';
  byId('notice').hidden = !message;
}

function connection(state) {
  byId('connection').dataset.state = state;
  byId('connection').textContent = labels[state];
}

const button = byId('refresh');
const results = byId('results');
const rows = byId('rows');
let refreshQueued = false;

async function refresh() {
  if (button.disabled) {
    refreshQueued = true;
    return;
  }
  button.disabled = true;
  results.setAttribute('aria-busy', 'true');
  byId('action').textContent = labels.refreshing;
  if (!rows.children.length) {
    byId('checked').textContent = labels.waiting;
    connection('connecting');
  }

  try {
    const response = await fetch('/api/refresh', { method: 'POST', cache: 'no-store' });
    if (!response.ok) throw new Error('refresh');
    const data = await response.json();
    const accounts = data.accounts || [];
    rows.replaceChildren(...accounts.map(row));
    tick();
    connection('online');
    notify(labels[data.error]);
    byId('count').textContent = accounts.length ? labels.count(accounts.length) : '';
    byId('checked').textContent = accounts.length ? labels.checked(
      new Date(data.checkedAt).toLocaleTimeString('en-GB', { hour12: false })
    ) : '';
  } catch {
    connection('offline');
    if (!rows.children.length) byId('checked').textContent = '';
    notify(labels.disconnected + (rows.children.length ? ' ' + labels.stale : ''));
  } finally {
    byId('loading').hidden = true;
    results.hidden = !rows.children.length;
    results.setAttribute('aria-busy', 'false');
    button.disabled = false;
    byId('action').textContent = labels.refresh;
    if (refreshQueued) {
      refreshQueued = false;
      refresh();
    }
  }
}

const dialog = byId('accountDialog');
const alias = byId('alias');
const signIn = byId('signIn');
const statusText = byId('loginStatus');
let loginRequest;

byId('addLabel').textContent = byId('addTitle').textContent = labels.add;
byId('aliasLabel').textContent = labels.alias;
byId('loginHelp').textContent = labels.help;
byId('cancelLogin').textContent = labels.cancel;
signIn.textContent = labels.signIn;

byId('add').addEventListener('click', () => {
  const names = new Set(Array.from(rows.querySelectorAll('.name'), node => node.textContent.toLowerCase()));
  const prefix = zh ? '账号' : 'Account';
  let next = names.size + 1;
  while (names.has(prefix.toLowerCase() + next)) next++;
  alias.value = prefix + next;
  statusText.textContent = '';
  dialog.showModal();
  alias.select();
});

function cancelLogin() {
  loginRequest?.abort();
  dialog.close();
}
byId('cancelLogin').addEventListener('click', cancelLogin);
dialog.addEventListener('cancel', cancelLogin);

byId('addForm').addEventListener('submit', async event => {
  event.preventDefault();
  if (loginRequest) return;
  const name = alias.value.trim();
  if (!/^[\p{L}\p{Nd}_-]{1,32}$/u.test(name)) {
    statusText.className = 'error';
    statusText.textContent = labels.invalidName;
    alias.focus();
    return;
  }
  loginRequest = new AbortController();
  signIn.disabled = alias.disabled = true;
  signIn.textContent = labels.pending;
  statusText.className = '';
  statusText.textContent = labels.waitingLogin;
  try {
    const response = await fetch('/api/accounts', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }), signal: loginRequest.signal
    });
    if (!response.ok) {
      const reason = (await response.text()).trim();
      statusText.className = 'error';
      statusText.textContent = labels[reason] || labels.loginFailed;
      return;
    }
    dialog.close();
    refresh();
  } catch (error) {
    if (error.name !== 'AbortError') {
      statusText.className = 'error';
      statusText.textContent = labels.disconnected;
    }
  } finally {
    loginRequest = null;
    signIn.disabled = alias.disabled = false;
    signIn.textContent = labels.signIn;
    if (dialog.open) alias.focus();
  }
});

button.addEventListener('click', refresh);
setInterval(tick, 1000);
document.addEventListener('visibilitychange', tick);
refresh();

// A static contour pattern drawn once at the current screen resolution.
function drawWaves() {
  const canvas = byId('waves');
  const width = canvas.clientWidth;
  const height = canvas.clientHeight;
  const ratio = Math.min(window.devicePixelRatio, 2);
  canvas.width = width * ratio;
  canvas.height = height * ratio;
  const ctx = canvas.getContext('2d');
  ctx.scale(width * ratio / 1200, height * ratio / 340);
  ctx.lineWidth = 0.85;
  for (let i = 0; i < 44; i++) {
    const t = i / 43;
    const ink = ctx.createLinearGradient(0, 0, 1200, 0);
    ink.addColorStop(0, 'rgba(99, 116, 255, 0)');
    ink.addColorStop(.34, 'rgba(99, 116, 255, .38)');
    ink.addColorStop(.65, 'rgba(100, 160, 255, .65)');
    ink.addColorStop(1, 'rgba(110, 225, 240, .24)');
    ctx.strokeStyle = ink;
    ctx.beginPath();
    ctx.moveTo(0, 180 + t * 150);
    ctx.bezierCurveTo(360, 330 - 360 * t, 410, -30 + 540 * t, 765, 150 + 120 * t);
    ctx.bezierCurveTo(940, 240 - 50 * t, 1020, -125 + 360 * t, 1220, 52 + 120 * t);
    ctx.stroke();
  }
}

drawWaves();
window.addEventListener('resize', drawWaves);
