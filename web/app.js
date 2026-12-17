'use strict';

const zh = navigator.language.toLowerCase().startsWith('zh');
const labels = zh ? {
  title: '额度概览', account: '账号', fiveHour: '5 小时剩余', weekly: '每周剩余',
  refresh: '全部刷新', refreshing: '刷新中', waiting: '正在读取额度…',
  online: '本地服务已连接', offline: '本地服务已断开', connecting: '正在连接',
  count: n => n + ' 个账号', checked: time => '上次刷新 ' + time,
  defaultName: '默认账号', unknown: '未提供',
  current: '当前', former: '曾用默认账号', pin: '独立登录',
  previous: '切换后需独立登录一次，之后可随时刷新额度。',
  pinHelp: email => '请在 ChatGPT 页面选择 ' + email + '。完成一次独立登录后，切换 Codex 账号也能刷新此账号的额度。',
  manage: '操作', remove: '移除', removeTitle: '确认移除监控？', confirmRemove: '确认移除',
  rename: '改名', renameTitle: '修改账号名称', renameLabel: '显示名称', saveName: '保存',
  renameHelp: '仅修改本机面板上的名称。登录状态和额度不受影响。',
  missingAccount: '此账号已移除或发生变化，请刷新后重试。',
  removeHelp: '停止监控此账号，保留本机登录。切换账号后仍会隐藏，可在“添加账号”中恢复。',
  restoreTitle: '恢复已移除的账号', restore: '恢复', monitorFailed: '更新监控列表失败，请刷新后重试。',
  empty: '当前没有监控的账号。点击“添加账号”即可添加或恢复。',
  add: '添加账号', alias: '账号别名', signIn: '前往登录', cancel: '取消',
  help: '可直接登录，也可复制链接到本机其他浏览器登录。',
  copyLogin: '复制登录链接', preparing: '正在生成登录链接…',
  copied: '链接已复制。请保持面板打开，在本机浏览器中完成登录。链接 5 分钟内有效，请勿分享。',
  manualCopy: '无法自动复制，请按 Ctrl+C 复制下方链接，在本机浏览器中打开。',
  linkFailed: '登录链接不可用，请重试或选择“前往登录”。',
  pending: '等待登录…', waitingLogin: '请在浏览器完成登录，成功后面板会自动刷新。',
  invalidName: '请使用 1–32 个字母、汉字、数字、短横线或下划线，避开 Windows 保留名。',
  duplicate: '这个别名已被占用，请换一个。', busy: '已有登录正在进行，请完成后再试。',
  loginTimeout: '登录超时，请重试。', loginFailed: '登录失败，请检查命令行窗口的提示后重试。',
  reset: time => '距重置 ' + time, day: n => n + ' 天 ', due: '已到重置时间，请刷新', noReset: '暂无重置时间',
  missingCLI: '未找到 Codex CLI。请安装后重新打开 CodexQuotaBoard。',
  profiles: '无法读取或保存账号列表，请检查本机文件夹权限。',
  relogin: '重新登录', needsLogin: '需要重新登录才能查看额度。',
  reloginHelp: (email, name) => '请在登录页面选择 ' + email + '，完成后面板会自动刷新。也可以在命令行窗口输入 login ' + name + '，登录后点击“全部刷新”。',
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
  current: 'Current', former: 'Previous default', pin: 'Sign in separately',
  previous: 'Sign in once to keep checking this account after switching.',
  pinHelp: email => 'Select ' + email + ' on the ChatGPT page. This separate sign-in keeps its quotas available when you switch Codex accounts.',
  manage: 'Actions', remove: 'Remove', removeTitle: 'Stop monitoring this account?', confirmRemove: 'Remove',
  rename: 'Rename', renameTitle: 'Rename account', renameLabel: 'Display name', saveName: 'Save',
  renameHelp: 'This changes the name on this dashboard only. Your login and quotas stay the same.',
  missingAccount: 'This account was removed or changed. Refresh and try again.',
  removeHelp: 'This account stays hidden when you switch. Your local sign-in is saved. Restore it from Add account.',
  restoreTitle: 'Restore removed accounts', restore: 'Restore', monitorFailed: 'Could not update the list. Refresh and try again.',
  empty: 'No accounts are being monitored. Choose Add account to add or restore one.',
  add: 'Add account', alias: 'Account name', signIn: 'Sign in', cancel: 'Cancel',
  help: 'Name the account, then sign in or copy the link to use another browser on this computer.',
  copyLogin: 'Copy sign-in link', preparing: 'Creating sign-in link…',
  copied: 'Link copied. Keep this dialog open and sign in on this computer within 5 minutes. Keep the link private.',
  manualCopy: 'Automatic copy failed. Press Ctrl+C to copy the link below and open it on this computer.',
  linkFailed: 'Sign-in link unavailable. Try again or choose Sign in.',
  pending: 'Signing in…', waitingLogin: 'Finish signing in through your browser. The dashboard will refresh automatically.',
  invalidName: 'Use 1–32 letters, digits, hyphens or underscores. Avoid Windows reserved names.',
  duplicate: 'That name is taken. Choose another.', busy: 'Finish the current sign-in first.',
  loginTimeout: 'Sign-in timed out. Try again.', loginFailed: 'Could not sign in. Check the console and try again.',
  reset: time => 'Resets in ' + time, day: n => n + 'd ', due: 'Reset due. Refresh to check.', noReset: 'Reset time unavailable',
  missingCLI: 'Codex CLI was not found. Install it and reopen CodexQuotaBoard.',
  profiles: 'Could not read or save the account list. Check local folder permissions.',
  relogin: 'Sign in again', needsLogin: 'Sign in again to check quotas.',
  reloginHelp: (email, name) => 'Choose ' + email + ' to refresh quotas automatically. Or type login ' + name + ' in the console, sign in and click Refresh all.',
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
for (const id of ['title', 'account', 'fiveHour', 'weekly', 'manage', 'removeTitle', 'confirmRemove', 'removeHelp', 'restoreTitle']) {
  byId(id).textContent = labels[id];
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function displayName(account) {
  return account.displayName || account.name || (account.error === 'previous' ? labels.former : labels.defaultName);
}

function target(account) {
  return account.ref || account.name;
}

function identity(account, index) {
  const cell = element('th', 'identity');
  cell.scope = 'row';
  const name = displayName(account);
  const letter = Array.from(account.displayName || account.name || account.email || name)[0].toUpperCase();
  const avatar = element('span', 'avatar color-' + (index % 5), letter);
  avatar.setAttribute('aria-hidden', 'true');
  const info = element('div', 'info');
  const heading = element('div', 'account-heading');
  heading.append(element('strong', 'name', name));
  if (account.current) heading.append(element('span', 'current', labels.current));
  info.append(heading);
  info.title = name;
  if (account.email) {
    const email = element('span', 'email', account.email);
    email.title = account.email;
    info.append(email);
  }
  if (account.ref && !account.name) {
    const pin = element('button', 'pin', labels.pin);
    pin.type = 'button';
    pin.title = labels.pinHelp(account.email);
    pin.setAttribute('aria-haspopup', 'dialog');
    pin.addEventListener('click', () => openLogin(account.email));
    info.append(pin);
  }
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
    const cell = element('td', 'issue');
    if (account.error === 'login' && account.ref && account.name) {
      const retry = element('button', 'relogin', labels.relogin);
      retry.type = 'button';
      retry.setAttribute('aria-label', labels.relogin + ' ' + displayName(account));
      retry.setAttribute('aria-haspopup', 'dialog');
      retry.addEventListener('click', () => openLogin(account.email, account));
      cell.append(element('span', '', labels.needsLogin), retry);
    } else if (account.error === 'login') {
      cell.textContent = labels.login(account.name ? 'login ' + displayName(account) : 'login');
    } else {
      cell.textContent = labels[account.error] || labels.failed;
    }
    cell.colSpan = 2;
    tr.append(cell);
  } else {
    tr.append(quota('fiveHour', account.fiveHour, account.fiveHourResetsAt),
      quota('weekly', account.weekly, account.weeklyResetsAt));
  }
  const actions = element('td', 'row-actions');
  function addAction(key, open) {
    const control = element('button', key, labels[key]);
    control.type = 'button';
    control.setAttribute('aria-label', labels[key] + ' ' + displayName(account));
    control.setAttribute('aria-haspopup', 'dialog');
    control.addEventListener('click', () => open(account));
    actions.append(control);
  }
  if (account.ref) addAction('rename', askRename);
  addAction('remove', askRemove);
  tr.append(actions);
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
let accounts = [];
let hiddenAccounts = [];
let listVersion = 0;

function renderAccounts() {
  rows.replaceChildren(...accounts.map(row));
  tick();
  results.hidden = !accounts.length;
  byId('count').textContent = labels.count(accounts.length);
  byId('restorePanel').hidden = !!loginRequest || !!reloginRef || hiddenAccounts.length === 0;
  byId('restoreList').replaceChildren(...hiddenAccounts.map(account => {
    const item = element('div', 'restore-item');
    const restore = element('button', 'restore', labels.restore);
    restore.type = 'button';
    restore.addEventListener('click', () => updateMonitoring(account, true));
    item.append(element('span', '', [displayName(account), account.email].filter(Boolean).join(' · ')), restore);
    return item;
  }));
}

async function refresh() {
  if (button.disabled) {
    refreshQueued = true;
    return;
  }
  button.disabled = true;
  const version = listVersion;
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
    if (version !== listVersion) return;
    accounts = data.accounts || [];
    hiddenAccounts = data.hidden || [];
    renderAccounts();
    connection('online');
    notify(labels[data.error] || (accounts.length ? '' : labels.empty));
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
const copyLogin = byId('copyLogin');
const loginLink = byId('loginLink');
const statusText = byId('loginStatus');
let loginRequest;
let reloginRef;
const removeDialog = byId('removeDialog');
let removing;
let updating = false;

const renameDialog = byId('renameDialog');
const newName = byId('newName');
const renameStatus = byId('renameStatus');
let renamingRef;
for (const id of ['renameTitle', 'renameLabel', 'saveName']) byId(id).textContent = labels[id];
byId('cancelRename').textContent = labels.cancel;
byId('cancelRename').addEventListener('click', () => renameDialog.close());
renameDialog.addEventListener('cancel', event => {
  if (updating) event.preventDefault();
});

function askRename(account) {
  renamingRef = account.ref;
  newName.value = account.displayName || account.name;
  newName.placeholder = displayName(account);
  byId('renameHelp').textContent = [account.email, labels.renameHelp].filter(Boolean).join(' · ');
  renameStatus.textContent = '';
  renameDialog.showModal();
  newName.select();
}

byId('renameForm').addEventListener('submit', async event => {
  event.preventDefault();
  if (updating) return;
  const name = newName.value.trim();
  if (!validName(name)) {
    renameStatus.textContent = labels.invalidName;
    newName.focus();
    return;
  }
  updating = true;
  renameStatus.textContent = '';
  const controls = renameDialog.querySelectorAll('button, input');
  controls.forEach(control => control.disabled = true);
  try {
    const response = await fetch('/api/accounts/rename', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ref: renamingRef, name })
    });
    if (!response.ok) {
      renameStatus.textContent = labels[(await response.text()).trim()] || labels.monitorFailed;
      return;
    }
    listVersion++;
    const index = accounts.findIndex(account => account.ref === renamingRef);
    renameDialog.close();
    if (index < 0) return refresh();
    accounts[index].displayName = name;
    renderAccounts();
    rows.children[index].querySelector('.rename').focus();
  } catch {
    renameStatus.textContent = labels.disconnected;
  } finally {
    controls.forEach(control => control.disabled = false);
    updating = false;
    if (renameDialog.open) newName.focus();
  }
});

function askRemove(account) {
  removing = account;
  const name = displayName(account);
  byId('removeTarget').textContent = account.email ? name + ' · ' + account.email : name;
  byId('removeStatus').textContent = '';
  removeDialog.showModal();
}

async function updateMonitoring(account, enabled) {
  if (updating || loginRequest) return;
  const name = target(account);
  updating = true;
  const currentDialog = enabled ? dialog : removeDialog;
  const status = enabled ? statusText : byId('removeStatus');
  status.textContent = '';
  currentDialog.querySelectorAll('button').forEach(control => control.disabled = true);
  try {
    const response = await fetch('/api/monitoring', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, enabled })
    });
    if (!response.ok) {
      status.className = 'error';
      status.textContent = response.status === 409 ? labels.busy : labels.monitorFailed;
      return;
    }
    listVersion++;
    currentDialog.close();
    if (!enabled) {
      accounts = accounts.filter(item => target(item) !== name);
      if (!hiddenAccounts.some(item => target(item) === name)) hiddenAccounts.push(account);
      renderAccounts();
      if (!accounts.length) {
        byId('checked').textContent = '';
        notify(labels.empty);
      }
    } else {
      refresh();
    }
  } catch {
    status.className = 'error';
    status.textContent = labels.disconnected;
  } finally {
    currentDialog.querySelectorAll('button').forEach(control => control.disabled = false);
    updating = false;
  }
}

byId('cancelRemove').textContent = labels.cancel;
byId('cancelRemove').addEventListener('click', () => removeDialog.close());
byId('confirmRemove').addEventListener('click', () => updateMonitoring(removing, false));
removeDialog.addEventListener('cancel', event => {
  if (updating) event.preventDefault();
});

byId('addLabel').textContent = byId('addTitle').textContent = labels.add;
byId('aliasLabel').textContent = labels.alias;
byId('loginHelp').textContent = labels.help;
byId('cancelLogin').textContent = labels.cancel;
signIn.textContent = labels.signIn;
copyLogin.textContent = labels.copyLogin;
loginLink.setAttribute('aria-label', labels.copyLogin);

byId('add').addEventListener('click', () => openLogin());
function openLogin(email, account) {
  if (loginRequest) return;
  reloginRef = account?.ref;
  alias.readOnly = !!account;
  byId('aliasLabel').textContent = account ? labels.renameLabel : labels.alias;
  byId('restorePanel').hidden = !!account || hiddenAccounts.length === 0;
  byId('restorePanel').open = false;
  statusText.textContent = '';
  if (account) {
    byId('addTitle').textContent = labels.relogin;
    byId('loginHelp').textContent = labels.reloginHelp(email, displayName(account));
    alias.value = displayName(account);
    dialog.showModal();
    signIn.focus();
    return;
  }
  byId('addTitle').textContent = email ? labels.pin : labels.add;
  byId('loginHelp').textContent = email ? labels.pinHelp(email) : labels.help;
  const names = new Set([...accounts, ...hiddenAccounts].flatMap(account =>
    [account.name, account.displayName].filter(Boolean).map(name => name.toLowerCase())));
  const prefix = zh ? '账号' : 'Account';
  let next = names.size + 1;
  while (names.has(prefix.toLowerCase() + next)) next++;
  alias.value = prefix + next;
  dialog.showModal();
  alias.select();
}

function cancelLogin() {
  loginRequest?.abort();
  dialog.close();
}
byId('cancelLogin').addEventListener('click', cancelLogin);
dialog.addEventListener('cancel', event => {
  if (updating) event.preventDefault();
  else cancelLogin();
});

function validName(name) {
  return /^[\p{L}\p{Nd}_-]{1,32}$/u.test(name);
}

async function copyLink(request) {
  copyLogin.disabled = true;
  try {
    await navigator.clipboard.writeText(loginLink.value);
    if (loginRequest !== request || request.signal.aborted) return;
    loginLink.hidden = true;
    statusText.textContent = labels.copied;
  } catch {
    if (loginRequest !== request || request.signal.aborted) return;
    statusText.textContent = labels.manualCopy;
    loginLink.hidden = false;
    loginLink.focus();
    loginLink.select();
  } finally {
    if (loginRequest === request) copyLogin.disabled = false;
  }
}

async function waitForLogin(response, request) {
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = '';
  while (true) {
    const { value, done } = await reader.read();
    request.signal.throwIfAborted();
    if (done) return 'loginFailed';
    buffer += value;
    const lines = buffer.split('\n');
    buffer = lines.pop();
    for (const line of lines) {
      const message = JSON.parse(line);
      if (message.status) return message.status;
      if (message.url) {
        loginLink.value = message.url;
        signIn.disabled = false;
        signIn.textContent = labels.signIn;
        copyLink(request);
      }
    }
  }
}

copyLogin.addEventListener('click', () => {
  if (loginLink.value) copyLink(loginRequest);
  else startLogin(true);
});
byId('addForm').addEventListener('submit', event => {
  event.preventDefault();
  if (loginLink.value) window.open(loginLink.value, '_blank', 'noopener,noreferrer');
  else startLogin(false);
});

async function startLogin(copy) {
  if (loginRequest || updating) return;
  const name = alias.value.trim();
  if (!reloginRef && !validName(name)) {
    statusText.className = 'error';
    statusText.textContent = labels.invalidName;
    alias.focus();
    return;
  }
  loginRequest = new AbortController();
  byId('restorePanel').hidden = true;
  copyLogin.disabled = signIn.disabled = alias.disabled = true;
  signIn.textContent = labels.pending;
  statusText.className = '';
  statusText.textContent = copy ? labels.preparing : labels.waitingLogin;
  try {
    const target = reloginRef ? { ref: reloginRef } : { name };
    const response = await fetch('/api/accounts', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...target, copyLink: copy }), signal: loginRequest.signal
    });
    if (!response.ok) {
      const reason = (await response.text()).trim();
      statusText.className = 'error';
      statusText.textContent = copy && reason === 'loginFailed' ? labels.linkFailed : labels[reason] || labels.loginFailed;
      return;
    }
    if (copy) {
      const result = await waitForLogin(response, loginRequest);
      if (result !== 'success') {
        statusText.className = 'error';
        statusText.textContent = labels[result] || labels.loginFailed;
        return;
      }
    }
    listVersion++;
    dialog.close();
    refresh();
  } catch (error) {
    if (error.name !== 'AbortError') {
      statusText.className = 'error';
      statusText.textContent = labels.disconnected;
    }
  } finally {
    loginRequest.abort();
    loginLink.value = '';
    loginLink.hidden = true;
    loginRequest = null;
    byId('restorePanel').hidden = !!reloginRef || hiddenAccounts.length === 0;
    copyLogin.disabled = signIn.disabled = alias.disabled = false;
    signIn.textContent = labels.signIn;
    if (dialog.open) alias.focus();
  }
}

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
