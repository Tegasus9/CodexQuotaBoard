<p align="center">
  <img src="web/mark.png" width="68" height="68" alt="">
</p>
<h1 align="center">EasyCodexMonitor</h1>
<p align="center">Check the <strong>five-hour</strong> and <strong>weekly</strong> quotas left on all your Codex accounts in one place.</p>
<p align="center">
  <a href="https://github.com/Tegasus9/EasyCodexMonitor/releases/latest/download/EasyCodexMonitor.exe"><strong>Download for Windows x64</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/EasyCodexMonitor/releases/latest">Release notes</a>
  &nbsp; · &nbsp;
  <a href="README.md">简体中文</a>
</p>

![Four sample accounts with five-hour and weekly quotas and one Refresh all button](docs/dashboard-en.png)

## Get started

You'll need Windows x64 and [Codex CLI](https://developers.openai.com/codex/cli/). If you already use Codex CLI on this PC, you're ready to go.

1. **Double-click `EasyCodexMonitor.exe`.** A console opens with the local address. Your default browser opens the dashboard and checks your quotas.
2. **Check the default account.** The monitor uses your current Codex CLI login. If prompted, type `login` in the console, press Enter, and sign in with ChatGPT in your browser.
3. **Click Refresh all** to update every account. Press `Ctrl+C` in the console when you want to stop the server.

The dashboard follows your browser language, with Chinese and English available. It checks quotas when the page opens and whenever you click Refresh all.

## Add another account

Type `login Work` in the **EasyCodexMonitor console** and press Enter. Select another ChatGPT account in the browser, finish signing in, then return to the dashboard and click **Refresh all**.

| Command | Action |
| --- | --- |
| `login` | Sign in to the default Codex CLI account |
| `login Work` | Add or sign back in to the account named `Work` |
| `login Personal` | Add a separate account named `Personal` |

Give each account a distinct name. Use 1–32 letters, digits, hyphens or underscores. The monitor loads your saved accounts the next time it starts.

## Read the dashboard

Both columns show **percent remaining**. In the sample screenshot, Work has 7% left in the five-hour window and 21% left in the weekly window.

| What you see | What it means or how to fix it |
| --- | --- |
| `0%` | The account has used its entire allowance for this window. Balances at or below 10% appear in red. |
| `—` | Codex didn't report that window. A weekly-only account still shows its weekly balance. |
| Login prompt or failed check | Check your connection. If the login expired, use `login` or `login Name` with the original name, then refresh. |
| Browser didn't open | Keep the console running and paste the `http://127.0.0.1:port/` address printed at the top into your browser. |

## Local data

The server listens only on `127.0.0.1` and chooses an available port at startup. It serves all dashboard assets locally and masks email addresses. EasyCodexMonitor queries `account/rateLimits/read` through Codex CLI. Codex manages sign-in credentials. Quota checks require a ChatGPT login. [Codex App Server](https://developers.openai.com/codex/app-server/) · [Authentication](https://developers.openai.com/codex/auth/)

Each additional account has its own `CODEX_HOME` under `%LOCALAPPDATA%\EasyCodexMonitor\accounts\<name>`. To hide one temporarily, close the monitor and rename `.monitor-ready` in that directory to `.monitor-hidden`. Restore the original filename to show it again.

<details>
<summary><strong>Build for Windows x64</strong></summary>

Install [Go 1.23 or later](https://go.dev/dl/) on Windows x64 and run these commands from the repository root. The generation step downloads a pinned version of [go-winres](https://github.com/tc-hib/go-winres) to embed the application icon and version information.

```powershell
go test ./...
go generate .
go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/EasyCodexMonitor.exe .
```

The output file, `dist\EasyCodexMonitor.exe`, includes the dashboard assets. To open the URL yourself during development, run `.\dist\EasyCodexMonitor.exe --no-browser`.

</details>
