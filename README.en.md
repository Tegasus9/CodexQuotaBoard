<p align="center">
  <img width="100%" src="docs/hero-en.png" alt="CodexQuotaBoard · Multi-account Codex quota monitor for Windows">
</p>
<p align="center">
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Tegasus9/CodexQuotaBoard?label=Release&amp;color=5366DB"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/Tegasus9/CodexQuotaBoard?label=Go&amp;color=087E98"></a>
  <a href="LICENSE"><img alt="GPL-3.0" src="https://img.shields.io/badge/License-GPL--3.0-058574"></a>
</p>
<p align="center">
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/download/v1.5.1/CodexQuotaBoard-v1.5.1.exe"><strong>Download v1.5.1 for Windows x64</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/releases/latest">Release notes</a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/CodexQuotaBoard/issues/new/choose">Report an issue</a>
  &nbsp; · &nbsp;
  <a href="README.md">简体中文</a>
</p>

Double-click the downloaded EXE to see the **five-hour and weekly quotas** left on each Codex account and **when each window resets**. Click **Add account** to sign in to another account or **Refresh all** to update every balance.

![Four sample accounts with five-hour and weekly balances. Work has 7% left in the five-hour window.](docs/dashboard-en.png)

Both columns show **percent remaining**. The sample dashboard highlights balances of 10% or less in red. `0%` means the allowance is exhausted. A dash (`—`) means Codex didn't report that window.

The countdown under each bar updates every second. Hover over it for the exact reset date and time in your local time zone. At zero, click **Refresh all** to check the new balance. “Reset time unavailable” means Codex didn't provide a timestamp.

## Quick start

**Upgrading from EasyCodexMonitor?** Close the old console and run the new EXE. Keep the original `%LOCALAPPDATA%\EasyCodexMonitor\accounts` folder in place. CodexQuotaBoard reuses it to preserve your sign-ins, display names and hidden accounts.

You'll need Windows x64 and [Codex CLI](https://developers.openai.com/codex/cli/). Quota checks require a ChatGPT login. An API key alone cannot report subscription quotas.

1. Under **Assets** on the [latest release](https://github.com/Tegasus9/CodexQuotaBoard/releases/latest), download the versioned EXE (for example, `CodexQuotaBoard-v1.5.1.exe`) and double-click it. Keep the console open while you use the dashboard.
2. If you're signed in to Codex CLI, your default account appears automatically. If prompted, type `login` in the **CodexQuotaBoard console**, press Enter and sign in through your browser.
3. Click **Refresh all** to update the balances. Press `Ctrl+C` in the console to stop the server.

## Add another account

1. Click **Add account** on the dashboard. Keep the suggested name (such as `Account2`) or choose a name like `Work`.
2. Click **Sign in** or choose **Copy sign-in link** to open the link yourself in another browser or private window on this computer. If the browser blocks clipboard access, press `Ctrl+C` to copy the selected link.
3. The dashboard refreshes automatically after sign-in. Repeat for each remaining account. Saved accounts load on the next launch.

Keep the dialog open and sign in within 5 minutes. You can copy the same link again while waiting. After cancellation or timeout, generate a new link. Keep the link private.

Choose a distinct name for each account. Use 1–32 letters, digits, hyphens or underscores. Avoid Windows reserved names. The dashboard follows your browser language and supports English and Chinese.

<details>
<summary><strong>Sign in or add an account from the console</strong></summary>

| Task | Console command |
| --- | --- |
| Sign in to the default account | `login` |
| Add an account | `login NewName` |
| Sign back in to a separate account | `login DisplayName` or `login OriginalAlias` |

Type the command in the CodexQuotaBoard console. After signing in, click **Refresh all**.

</details>

## Rename an account

Click **Rename** on an account row, enter the new display name and press Enter or click **Save**. You can rename recognized default accounts and separate sign-ins. The name stays with the account across switches, restarts and removal followed by restoration.

Use the same characters as when adding an account. Choose a name that differs from other display names and sign-in aliases. Renaming keeps the original sign-in directory. If you rename a separate account from `Work` to `Studio`, both `login Studio` and `login Work` use the same directory. For a default account without a separate sign-in, use `login`.

## Switch Codex accounts

After switching, click **Refresh all**. **Current** marks your active Codex CLI login. The dashboard keeps the saved name and shows one row per email and workspace. Addresses with the same first four characters stay distinct.

- To **keep checking quotas after switching**, click **Sign in separately** under the default account and select that same ChatGPT account once. Skip this if it already has a saved name.
- If you've **already switched**, the dashboard keeps accounts it has seen since the update. Click **Sign in separately** on a **Previous default** row to reconnect. The row shows no stale balances.
- If you **switched before upgrading** and never saved the old login separately, use **Add account** once. Check **Restore removed accounts** first for an existing sign-in.

## Remove or restore an account

Click **Remove** on the unwanted row. Check the name and masked email, then confirm. This hides all matching sign-ins for that account. The choice persists across switches and restarts and preserves your local Codex sign-ins.

To undo this, open **Add account → Restore removed accounts** and click **Restore** next to the name. This also works for the default account.

## Local data and sign-in

- **Local server.** The dashboard listens on `127.0.0.1` and picks an available port at startup. The EXE includes all web assets. Masked emails show up to four characters before the domain, for example `alex***@example.com`.
- **Quota checks.** Codex CLI connects to the service. The monitor calls `account/rateLimits/read`, identifies the 300-minute and 10,080-minute windows and calculates how much remains. [Codex App Server](https://developers.openai.com/codex/app-server/)
- **Account storage.** The default account uses your current CLI login. On a fresh installation, each additional account has its own `CODEX_HOME` at `%LOCALAPPDATA%\CodexQuotaBoard\accounts\<name>`. If both account folders exist, the new one takes precedence. Codex manages the credentials. [Codex authentication](https://developers.openai.com/codex/auth/)
- **Account matching.** The monitor hashes the full email and workspace name reported by the CLI. The local `accounts\.monitor-accounts.json` file stores hashes, masked addresses, random identifiers, aliases and monitoring preferences. It contains no full emails, quota history or credentials. Keep this file private.

## Common questions

<details>
<summary><strong>The browser didn't open or the dashboard went offline. How do I reconnect?</strong></summary>

Check that the console is still running. Paste the `http://127.0.0.1:port/` address at the top of the console into your browser. After a restart, use the address from the new window.

</details>

<details>
<summary><strong>What if the app can't find Codex CLI or one account fails to load?</strong></summary>

Run `codex --version` in PowerShell to check the CLI. Restart the monitor after installing or updating it. If only one account fails, check your connection and sign-in status. If the row shows **Sign in again**, click it, check the display name and masked email, then choose **Sign in** or **Copy sign-in link**. Select the matching ChatGPT account. The dashboard refreshes automatically. If the row shows a console command, follow the prompt and click **Refresh all** after signing in.

</details>

<details>
<summary><strong>How do I build the Windows x64 executable?</strong></summary>

Install [Go 1.23 or later](https://go.dev/dl/) and run these commands from the repository root. The generation step downloads a pinned version of [go-winres](https://github.com/tc-hib/go-winres) to embed the icon and version information.

```powershell
go test ./...
go generate .
go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/CodexQuotaBoard.exe .
```

To open the URL yourself, run `.\dist\CodexQuotaBoard.exe --no-browser` and copy the address from the console.

</details>

## Contribute

[Report a bug](https://github.com/Tegasus9/CodexQuotaBoard/issues/new?template=bug.yml), [suggest an improvement](https://github.com/Tegasus9/CodexQuotaBoard/issues/new?template=idea.yml) or [contribute code](.github/CONTRIBUTING.md) in English or Chinese. Remove personal information from screenshots before sharing them.

Licensed under the [GNU General Public License, version 3](LICENSE) (`GPL-3.0-only`).
