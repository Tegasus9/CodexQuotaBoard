'use strict';

const zh = navigator.language.toLowerCase().startsWith('zh');
const labels = zh ? {
  title: '额度概览', account: '账号', fiveHour: '5 小时剩余', weekly: '每周剩余',
  refresh: '全部刷新', refreshing: '刷新中', waiting: '正在读取额度…',
  online: '本地服务已连接', offline: '本地服务已断开', connecting: '正在连接',
  count: n => n + ' 个账号', checked: time => '上次刷新 ' + time,
  defaultName: '默认账号', unknown: '未提供',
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

function quota(key, value) {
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
  cell.append(meter);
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
    tr.append(quota('fiveHour', account.fiveHour), quota('weekly', account.weekly));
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

async function refresh() {
  if (button.disabled) return;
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
  }
}

button.addEventListener('click', refresh);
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
