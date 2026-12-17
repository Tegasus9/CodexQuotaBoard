<p align="center">
  <img width="100%" src="docs/hero-zh.png" alt="CodexQuotaBoard · Windows 多账号 Codex 额度监控">
</p>
<p align="center">
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/latest"><img alt="最新版本" src="https://img.shields.io/github/v/release/Tegasus9/CodexQuotaBoard?label=Release&amp;color=5366DB"></a>
  <a href="go.mod"><img alt="Go 版本" src="https://img.shields.io/github/go-mod/go-version/Tegasus9/CodexQuotaBoard?label=Go&amp;color=087E98"></a>
  <a href="LICENSE"><img alt="GPL-3.0" src="https://img.shields.io/badge/License-GPL--3.0-058574"></a>
</p>
<p align="center">
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/download/v1.5.1/CodexQuotaBoard-v1.5.1.exe"><strong>下载 Windows x64 版 v1.5.1</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/latest">发行说明</a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/issues/new/choose">问题反馈</a>
  &nbsp; · &nbsp;
  <a href="README.en.md">English</a>
</p>

双击下载的 EXE，在默认浏览器里查看多个 Codex 账号的 **5 小时和每周剩余额度**，以及各自的**重置倒计时**。点击 **添加账号** 登录其他账号，点击 **全部刷新** 更新所有余额。

![四个示例账号的剩余额度，Work 账号的 5 小时额度降至 7% 时标红](docs/dashboard-zh.png)

图中使用示例数据。两列都表示**还能用多少**。余额降至 10% 及以下时标红，`0%` 表示用完，`—` 表示 Codex 未提供该时段的数据。

每个进度条下的倒计时按秒更新，鼠标悬停可查看本地重置日期和时间。倒计时到零后，点击 **全部刷新** 查询新余额。若 Codex 没有返回重置时间，页面会标明“暂无重置时间”。

## 快速开始

**从 EasyCodexMonitor 升级**时，关闭旧版窗口，直接运行新版 EXE。新版会沿用原有的 `%LOCALAPPDATA%\EasyCodexMonitor\accounts` 目录，保留登录、显示名称和已移除的账号。请保留该目录，无需手动迁移。

需要 Windows x64 和 [Codex CLI](https://developers.openai.com/codex/cli/)。额度查询使用 ChatGPT 登录，只有 API Key 的账号无法查询订阅额度。

1. 在[最新版本](https://github.com/Tegasus9/CodexQuotaBoard/releases/latest)的 **Assets** 中下载带版本号的 EXE（例如 `CodexQuotaBoard-v1.5.1.exe`），双击运行。保留弹出的命令行窗口，浏览器会自动打开。
2. 已登录 Codex CLI 的默认账号会直接显示。如果页面提示登录，在 **CodexQuotaBoard 窗口**输入 `login`，按回车，在浏览器中完成登录。
3. 点击 **全部刷新** 查看最新余额。用完后，在命令行窗口按 `Ctrl+C` 关闭服务。

## 添加其他账号

1. 点击页面右上角的 **添加账号**。保留自动建议的别名（如 `账号2`），或改成 `Work` 等容易辨认的名字。
2. 点击 **前往登录**，或点击 **复制登录链接**，在本机其他浏览器或无痕窗口中粘贴并打开链接。复制时不会自动打开浏览器。若浏览器禁止自动复制，按 `Ctrl+C` 复制面板中已选中的链接。
3. 完成登录后，面板会自动刷新。依次添加其余账号，下次打开时会自动载入。

请保持添加账号面板打开，在 5 分钟内完成登录。等待期间可以重复复制同一链接。取消或超时后请重新生成链接。请勿将链接分享给他人。

别名支持 1–32 个字母、汉字、数字、短横线或下划线，避开 Windows 保留名。每个账号使用不同的别名。页面跟随浏览器语言显示中文或英文。

<details>
<summary><strong>使用命令行添加或重新登录账号</strong></summary>

| 想做什么 | 在命令行窗口输入 |
| --- | --- |
| 登录默认账号 | `login` |
| 添加一个账号 | `login 新别名` |
| 重新登录独立账号 | `login 显示名称` 或 `login 原别名` |

在 CodexQuotaBoard 窗口输入命令。登录成功后点击 **全部刷新**。

</details>

## 修改账号名称

在账号右侧点击 **改名**，输入新名称后按回车或点击 **保存**。已识别的默认账号和独立登录的账号都可以改名。切换账号、重启程序或移除后恢复时，显示名称都会保留。

名称沿用添加账号时的字符规则，不能与其他账号的名称或登录别名重复。改名会保留原登录目录。比如把独立账号 `Work` 改为 `工作号` 后，`login 工作号` 和 `login Work` 都会打开同一个登录目录。仅使用默认登录的账号仍用 `login`。

## 切换 Codex 账号

切换后点击 **全部刷新**。标有 **当前** 的是 Codex CLI 正在使用的账号。已添加的账号保留原别名，同一邮箱和工作区只显示一行。即使邮箱前四位相同，也会分别识别。

- **希望切换后仍能查余额**时，在默认账号下点击 **独立登录**，选中同一个 ChatGPT 账号并完成一次登录。已经有独立别名的账号无需重复操作。
- **已经切换**时，新版识别过的账号会保留在列表里。若显示 **曾用默认账号**，点击该行的 **独立登录** 即可继续查询。未连接时不展示旧余额。
- **从旧版升级**时，如果之前的默认账号已经切走且从未独立登录，请用 **添加账号** 登录一次。也可以先查看 **恢复已移除的账号**。

## 移除与恢复监控

在账号所在行点击 **移除**，核对别名和掩码邮箱，再点 **确认移除**。同一账号的多个登录会一起隐藏。切换或重启后选择仍然有效，Codex 登录会保留。

误删时，打开 **添加账号 → 恢复已移除的账号**，在对应别名旁点击 **恢复**。默认账号也可用同样的方式移除或恢复。

## 本机数据与登录

- **本地服务**只监听 `127.0.0.1`，每次启动选择空闲端口。网页资源随 EXE 一起提供。邮箱显示用户名的前四个字符和域名，例如 `alex***@example.com`。
- **额度查询**由本机 Codex CLI 联网完成。监控程序通过 `account/rateLimits/read` 读取用量，按 300 和 10,080 分钟识别两个窗口，再计算剩余百分比。[Codex App Server](https://developers.openai.com/codex/app-server/)
- **账号隔离**由不同的 `CODEX_HOME` 实现。默认账号沿用当前 CLI 登录。全新安装时，每个额外账号使用独立目录 `%LOCALAPPDATA%\CodexQuotaBoard\accounts\<别名>`。如果新旧账号目录都存在，优先使用新目录。登录凭据由 Codex 管理。[Codex 登录说明](https://developers.openai.com/codex/auth/)
- **账号识别**使用 CLI 返回的完整邮箱和工作区名称计算本地摘要。账号目录下的 `.monitor-accounts.json` 保存摘要、掩码邮箱、随机标识、别名和监控状态，不保存完整邮箱、余额或登录凭据。请勿公开此文件。

## 常见问题

<details>
<summary><strong>浏览器没有打开，或页面提示服务已断开</strong></summary>

确认命令行窗口仍在运行，复制窗口顶部的 `http://127.0.0.1:端口/` 到浏览器。重启程序后请使用新窗口里的地址。

</details>

<details>
<summary><strong>找不到 Codex CLI，或某个账号读取失败</strong></summary>

在 PowerShell 中运行 `codex --version` 检查 CLI。安装或更新后重启监控程序。若只有一个账号失败，检查网络和该账号的登录状态。若该行显示 **重新登录**，点击后核对显示名称和掩码邮箱，选择 **前往登录** 或 **复制登录链接**，在登录页选择对应的 ChatGPT 账号。成功后面板会自动刷新。若页面提示输入命令，请按提示登录并点击 **全部刷新**。

</details>

<details>
<summary><strong>怎样从源码构建 Windows x64 版？</strong></summary>

安装 [Go 1.23 或更高版本](https://go.dev/dl/)，在仓库根目录运行以下命令。`go generate` 会下载指定版本的 [go-winres](https://github.com/tc-hib/go-winres)，用于写入图标和版本信息。

```powershell
go test ./...
go generate .
go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/CodexQuotaBoard.exe .
```

运行 `.\dist\CodexQuotaBoard.exe --no-browser` 可手动打开命令行中显示的地址。

</details>

## 参与项目

欢迎用中文或英文[报告问题](https://github.com/Tegasus9/CodexQuotaBoard/issues/new?template=bug.yml)、[提出建议](https://github.com/Tegasus9/CodexQuotaBoard/issues/new?template=idea.yml)或[贡献代码](.github/CONTRIBUTING.md)。分享截图前请遮盖个人信息。

本项目采用 [GNU GPL 第 3 版](LICENSE)（`GPL-3.0-only`）。
