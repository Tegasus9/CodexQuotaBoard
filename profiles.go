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

const (
	readyFile         = ".monitor-ready"
	hiddenFile        = ".monitor-hidden"
	defaultHiddenFile = ".default-hidden"
)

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

func profiles(root string) ([]profile, []string, error) {
	var accounts []profile
	var hidden []string
	// The default profile uses the CLI's home, so its opt-out lives here.
	if _, err := os.Stat(filepath.Join(root, defaultHiddenFile)); os.IsNotExist(err) {
		accounts = append(accounts, profile{})
	} else if err != nil {
		return nil, nil, err
	} else {
		hidden = append(hidden, "")
	}
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return accounts, hidden, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !validName(entry.Name()) {
			continue
		}
		home := filepath.Join(root, entry.Name())
		// A cancelled browser login must not leave a permanent empty row.
		if _, err := os.Stat(filepath.Join(home, readyFile)); err == nil {
			accounts = append(accounts, profile{name: entry.Name(), home: home})
		} else if _, err := os.Stat(filepath.Join(home, hiddenFile)); err == nil {
			hidden = append(hidden, entry.Name())
		}
	}
	return accounts, hidden, nil
}

var (
	errLoginBusy  = errors.New("已有登录正在进行 / Another sign-in is in progress")
	errDuplicate  = errors.New("account name already in use")
	errMissingCLI = errors.New("请安装 Codex CLI / Install Codex CLI   https://developers.openai.com/codex/cli/")
)

// Both entry points share the Codex login callback, so only run one at a time.
type loginManager struct {
	root     string
	mu       sync.Mutex
	state    sync.Mutex
	revision uint64
}

func (m *loginManager) webLogin(ctx context.Context, target string, sendLink func(string) error) error {
	return m.login(ctx, target, true, sendLink)
}

// The dashboard supplies a stable row handle. Console users can also type
// the display name or an original alias, including a secondary login.
func (book accountBook) loginAlias(target string) (string, error) {
	byRef := validRef(target)
	for _, a := range book {
		if !byRef {
			for _, alias := range a.Aliases {
				if strings.EqualFold(alias, target) {
					return alias, nil
				}
			}
		}
		if (byRef && a.Ref == target) || (!byRef && strings.EqualFold(a.DisplayName, target)) {
			if (byRef && a.Hidden) || len(a.Aliases) == 0 || !validName(a.Aliases[0]) {
				return "", os.ErrNotExist
			}
			return a.Aliases[0], nil
		}
	}
	if byRef {
		return "", os.ErrNotExist
	}
	return target, nil
}

// A legacy or unreadable profile may have no identity in the book yet.
// Ignore interrupted logins that never created a marker.
func profileExists(home string) bool {
	for _, marker := range []string{readyFile, hiddenFile} {
		if _, err := os.Stat(filepath.Join(home, marker)); !os.IsNotExist(err) {
			return true
		}
	}
	return false
}

// Rename the identity without moving any CLI home.
func (m *loginManager) rename(ref, name string) error {
	if !validRef(ref) || !validName(name) {
		return os.ErrInvalid
	}
	if !m.mu.TryLock() {
		return errLoginBusy
	}
	defer m.mu.Unlock()
	m.state.Lock()
	defer m.state.Unlock()
	book, err := readBook(m.root)
	if err != nil {
		return err
	}
	for _, a := range book {
		if a.Ref != ref || a.Hidden {
			continue
		}
		if book.nameTaken(name, a) || (!a.hasAlias(name) && profileExists(filepath.Join(m.root, name))) {
			return errDuplicate
		}
		a.DisplayName = name
		if err := book.save(m.root); err != nil {
			return err
		}
		m.revision++
		return nil
	}
	return os.ErrNotExist
}

// Identified rows use stable handles. Legacy opt-outs and unreadable profiles
// still use their original file markers.
func (m *loginManager) setMonitored(name string, enabled bool) error {
	if !m.mu.TryLock() {
		return errLoginBusy
	}
	defer m.mu.Unlock()
	m.state.Lock()
	defer m.state.Unlock()
	m.revision++
	if validRef(name) {
		book, err := readBook(m.root)
		if err != nil {
			return err
		}
		return book.setHidden(m.root, name, !enabled)
	}
	if name == "" {
		path := filepath.Join(m.root, defaultHiddenFile)
		if enabled {
			if err := os.Remove(path); !os.IsNotExist(err) {
				return err
			}
			return nil
		}
		if err := os.MkdirAll(m.root, 0700); err != nil {
			return err
		}
		return os.WriteFile(path, nil, 0600)
	}
	if !validName(name) {
		return os.ErrInvalid
	}
	home := filepath.Join(m.root, name)
	if info, err := os.Lstat(home); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return os.ErrNotExist
	}
	from, to := filepath.Join(home, readyFile), filepath.Join(home, hiddenFile)
	if enabled {
		from, to = to, from
	}
	if _, err := os.Stat(from); os.IsNotExist(err) {
		// A retry succeeds only if this profile already has the target marker.
		_, err = os.Stat(to)
		return err
	}
	return os.Rename(from, to)
}

func (m *loginManager) login(ctx context.Context, name string, fromWeb bool, sendLink func(string) error) error {
	if !m.mu.TryLock() {
		return errLoginBusy
	}
	defer m.mu.Unlock()

	cli := findCLI()
	if cli == "" {
		return errMissingCLI
	}
	var account profile
	byRef := fromWeb && validRef(name)
	addOnly := fromWeb && !byRef
	if name != "" || fromWeb {
		if !byRef && !validName(name) {
			return errors.New("别名限 1–32 个字母、汉字、数字、- 或 _，请避开 Windows 保留名\n  Use 1–32 letters, digits, - or _ and avoid Windows reserved names.")
		}
		book, err := readBook(m.root)
		if err != nil {
			return err
		}
		if !addOnly {
			name, err = book.loginAlias(name)
			if err != nil {
				return err
			}
		}
		account.home = filepath.Join(m.root, name)
		if addOnly && (book.nameTaken(name, nil) || profileExists(account.home)) {
			return errDuplicate
		}
		if byRef {
			if _, err := os.Stat(filepath.Join(account.home, readyFile)); err != nil {
				return err
			}
		}
		if err := os.MkdirAll(account.home, 0700); err != nil {
			return err
		}
	}
	if sendLink != nil {
		cmd := account.command(ctx, cli, "app-server")
		if err := runAppServer(cmd, func(s appServer) error { return s.loginLink(sendLink) }); err != nil {
			return err
		}
	} else {
		cmd := account.command(ctx, cli, "login")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if !fromWeb {
			cmd.Stdin = os.Stdin
		}
		if err := cmd.Run(); err != nil {
			return errors.New("登录未完成，请重试 / Login incomplete. Please try again.")
		}
	}
	m.state.Lock()
	defer m.state.Unlock()
	m.revision++
	if name != "" {
		if !fromWeb {
			book, err := readBook(m.root)
			if err != nil {
				return err
			}
			// Keep visible aliases through a failed first refresh. Reconciliation
			// will move the alias if Codex reports a different identity.
			if a := book.alias(name); a != nil && a.Hidden {
				if err := book.forgetAlias(m.root, name); err != nil {
					return err
				}
			}
		}
		if _, err := os.Stat(filepath.Join(account.home, hiddenFile)); err == nil {
			return os.Rename(filepath.Join(account.home, hiddenFile), filepath.Join(account.home, readyFile))
		}
		return os.WriteFile(filepath.Join(account.home, readyFile), nil, 0600)
	}
	if err := os.Remove(filepath.Join(m.root, defaultHiddenFile)); !os.IsNotExist(err) {
		return err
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
		if err := logins.login(ctx, name, false, nil); err != nil {
			fmt.Println(" ", err)
		} else {
			fmt.Println("  登录成功，请在浏览器点击「全部刷新」/ Signed in. Click Refresh all in the browser.")
		}
	}
}
