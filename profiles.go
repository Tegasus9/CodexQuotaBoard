package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

const readyFile = ".monitor-ready"

func validName(name string) bool {
	if name == "" || !filepath.IsLocal(name) || utf8.RuneCountInString(name) > 32 {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func profiles(root string) ([]profile, error) {
	accounts := []profile{{}}
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return accounts, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !validName(entry.Name()) {
			continue
		}
		home := filepath.Join(root, entry.Name())
		// A cancelled browser login must not leave a permanent empty row.
		if _, err := os.Stat(filepath.Join(home, readyFile)); err == nil {
			accounts = append(accounts, profile{name: entry.Name(), home: home})
		}
	}
	return accounts, nil
}

var (
	errLoginBusy  = errors.New("已有登录正在进行 / Another sign-in is in progress")
	errDuplicate  = errors.New("account name already in use")
	errMissingCLI = errors.New("请安装 Codex CLI / Install Codex CLI   https://developers.openai.com/codex/cli/")
)

// Both entry points share the Codex login callback, so only run one at a time.
type loginManager struct {
	root string
	mu   sync.Mutex
}

func (m *loginManager) add(ctx context.Context, name string) error {
	return m.login(ctx, name, true)
}

func (m *loginManager) login(ctx context.Context, name string, addOnly bool) error {
	if !m.mu.TryLock() {
		return errLoginBusy
	}
	defer m.mu.Unlock()

	cli := findCLI()
	if cli == "" {
		return errMissingCLI
	}
	var account profile
	if name != "" || addOnly {
		if !validName(name) {
			return errors.New("别名限 1–32 个字母、汉字、数字、- 或 _，请避开 Windows 保留名\n  Use 1–32 letters, digits, - or _ and avoid Windows reserved names.")
		}
		account.home = filepath.Join(m.root, name)
		if addOnly {
			// Leave saved and temporarily hidden profiles alone. An interrupted
			// login without either marker can be retried under the same name.
			for _, marker := range []string{readyFile, ".monitor-hidden"} {
				if _, err := os.Stat(filepath.Join(account.home, marker)); !os.IsNotExist(err) {
					return errDuplicate
				}
			}
		}
		if err := os.MkdirAll(account.home, 0700); err != nil {
			return err
		}
	}
	cmd := account.command(ctx, cli, "login")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if !addOnly {
		cmd.Stdin = os.Stdin
	}
	if err := cmd.Run(); err != nil {
		return errors.New("登录未完成，请重试 / Login incomplete. Please try again.")
	}
	if name != "" {
		return os.WriteFile(filepath.Join(account.home, readyFile), nil, 0600)
	}
	return nil
}

func console(ctx context.Context, logins *loginManager) {
	fmt.Println("  login         登录默认账号       Sign in to the default Codex account")
	fmt.Println("  login Work    添加或重登其他账号  Add or sign in to an account named Work")
	fmt.Println("  Ctrl+C        退出本地服务       Stop the local server")
	if findCLI() == "" {
		fmt.Println("\n  请安装 Codex CLI / Install Codex CLI")
		fmt.Println("  https://developers.openai.com/codex/cli/")
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n  > ")
		if !scanner.Scan() {
			return
		}
		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}
		if !strings.EqualFold(args[0], "login") || len(args) > 2 {
			fmt.Println("  用法 / Usage   login   |   login Work")
			continue
		}
		var name string
		if len(args) == 2 {
			name = args[1]
		}
		if err := logins.login(ctx, name, false); err != nil {
			fmt.Println(" ", err)
		} else {
			fmt.Println("  登录成功，请在浏览器点击「全部刷新」/ Signed in. Click Refresh all in the browser.")
		}
	}
}
