# 参与 EasyCodexMonitor · Contributing

[简体中文](../README.md) · [English](../README.en.md) · [Issues](https://github.com/Tegasus9/EasyCodexMonitor/issues)

## 提交改进

欢迎用中文或英文提交问题和拉取请求。项目聚焦于在一个页面比较多个账号的 5 小时和每周剩余额度与重置时间。修改界面后，请验证添加、移除、恢复账号和全部刷新。

- **报告问题**时请附上版本、操作步骤和实际结果。涉及账号时，用示例别名和虚构数据替代真实信息。
- **修改程序**时，先运行下方检查，再手动确认双击启动、浏览器打开和全部刷新。改动额度解析时，请覆盖只返回周额度和真实余额为零这两种情况。
- **提交拉取请求**时，简述变更原因和验证结果。调整界面时附上示例截图。用法变化时请同步更新两份 README。

## Propose a change

Issues and pull requests are welcome in English or Chinese. The dashboard compares five-hour and weekly balances and reset times across accounts. Check adding, removing and restoring accounts as well as **Refresh all** after UI changes.

- **Bug reports** should include versions, steps and the observed result. Use sample names and fictional account data.
- **Code changes** should pass the checks below. Verify that double-clicking the EXE opens the browser and that Refresh all updates the dashboard. When changing the parser, cover weekly-only responses and a genuine zero balance.
- **Pull requests** should explain the reason for the change and how you tested it. Include sample screenshots for UI changes and update both READMEs if usage changes.

## 本机检查 · Local checks

Windows x64 · [Go 1.23+](https://go.dev/dl/) · [Codex CLI](https://developers.openai.com/codex/cli/)

```powershell
go test ./...
go vet ./...
go generate .
go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/EasyCodexMonitor.exe .
```

| 位置 · Files | 用途 · Purpose |
| --- | --- |
| [codex.go](../codex.go) | Codex 接口与额度换算 · App Server protocol and remaining quota calculation |
| [profiles.go](../profiles.go) | 账号登录与独立目录 · Sign-in and account directories |
| [main.go](../main.go) · [server.go](../server.go) | 本机启动、并发刷新 · Local startup and concurrent refreshes |
| [web/](../web/) | 内嵌界面与中英文案 · Embedded dashboard and translations |
