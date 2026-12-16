<p align="center">
  <img src="web/mark.png" width="68" height="68" alt="">
</p>
<h1 align="center">EasyCodexMonitor</h1>
<p align="center">在一个页面查看多个 Codex 账号的 <strong>5 小时</strong>和<strong>每周</strong>剩余额度。</p>
<p align="center">
  <a href="https://github.com/Tegasus9/EasyCodexMonitor/releases/latest/download/EasyCodexMonitor.exe"><strong>下载 Windows x64 版</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/Tegasus9/EasyCodexMonitor/releases/latest">版本说明</a>
  &nbsp; · &nbsp;
  <a href="README.en.md">English</a>
</p>

![四个示例账号的 5 小时和每周剩余额度，右上角为全部刷新按钮](docs/dashboard-zh.png)

## 开始使用

准备一台 Windows x64 电脑，安装 [Codex CLI](https://developers.openai.com/codex/cli/)。如果本机已有可用的 Codex CLI，直接开始即可。

1. **双击 `EasyCodexMonitor.exe`。** 命令行窗口会显示本机地址，默认浏览器会自动打开并读取额度。
2. **查看默认账号。** 程序沿用 Codex CLI 的 ChatGPT 登录。如果页面提示登录，在刚打开的命令行窗口中输入 `login`，按回车，在浏览器里完成授权。
3. **点击「全部刷新」。** 页面会重新查询所有账号。用完后，在命令行窗口按 `Ctrl+C` 即可停止服务。

页面随浏览器语言显示中文或英文。每次打开页面时查询一次，之后由你手动刷新。

## 添加第二个账号

在 **EasyCodexMonitor 的命令行窗口**输入 `login Work` 并按回车。在浏览器里选择另一个 ChatGPT 账号，完成登录后回到监控页，点击「全部刷新」。

| 命令 | 用途 |
| --- | --- |
| `login` | 登录当前 Codex CLI 的默认账号 |
| `login Work` | 添加或重新登录名为 `Work` 的账号 |
| `login 个人` | 用中文别名添加另一个账号 |

每个账号使用不同的别名。别名可用 1–32 个字母、汉字、数字、短横线或下划线。下次启动时，程序会自动载入已添加的账号。

## 读懂余额

两列都显示**剩余百分比**。例如，截图中的 Work 账号在 5 小时窗口还剩 7%，在每周窗口还剩 21%。截图使用示例数据。

| 页面显示 | 含义或处理方式 |
| --- | --- |
| `0%` | 这个窗口的额度已经用完。剩余额度在 10% 及以下时标红。 |
| `—` | Codex 没有返回该窗口的额度。账号只有周额度时，仍可查看周余额。 |
| 提示登录或读取失败 | 检查网络。登录失效时，用原来的 `login` 或 `login 别名` 重新登录，再刷新。 |
| 浏览器没有自动打开 | 保持命令行窗口开启，把窗口顶部的 `http://127.0.0.1:端口/` 地址复制到浏览器。 |

## 本机数据

服务只监听 `127.0.0.1`，每次启动自动选择空闲端口。页面从本机加载，邮箱经过遮盖。EasyCodexMonitor 通过 Codex CLI 的 `account/rateLimits/read` 读取额度，登录凭据由 Codex 管理。查询需要使用 ChatGPT 登录。[Codex App Server](https://developers.openai.com/codex/app-server/) · [登录方式](https://developers.openai.com/codex/auth/)

每个额外账号使用独立的 `CODEX_HOME`，位于 `%LOCALAPPDATA%\EasyCodexMonitor\accounts\<别名>`。如果想暂时隐藏某个账号，退出程序后将其目录内的 `.monitor-ready` 改名为 `.monitor-hidden`。改回原名即可恢复显示。

<details>
<summary><strong>从源码构建 Windows x64 版</strong></summary>

在 Windows x64 上安装 [Go 1.23 或更高版本](https://go.dev/dl/)，在仓库根目录运行以下命令。`go generate` 会下载指定版本的 [go-winres](https://github.com/tc-hib/go-winres)，用于写入应用图标和版本信息。

```powershell
go test ./...
go generate .
go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/EasyCodexMonitor.exe .
```

生成的 `dist\EasyCodexMonitor.exe` 已包含网页资源。调试时可运行 `.\dist\EasyCodexMonitor.exe --no-browser`，自行打开命令行中显示的地址。

</details>
