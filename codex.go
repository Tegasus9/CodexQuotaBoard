package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type profile struct {
	name string
	home string // Empty uses the current Codex CLI login.
}

type balance struct {
	key              string   // Local comparison only. Never send a fingerprint to the browser.
	Ref              string   `json:"ref,omitempty"`
	DisplayName      string   `json:"displayName,omitempty"`
	Current          bool     `json:"current,omitempty"`
	Name             string   `json:"name"`
	Email            string   `json:"email,omitempty"`
	FiveHour         *float64 `json:"fiveHour"`
	Weekly           *float64 `json:"weekly"`
	FiveHourResetsAt int64    `json:"fiveHourResetsAt,omitempty"`
	WeeklyResetsAt   int64    `json:"weeklyResetsAt,omitempty"`
	Error            string   `json:"error,omitempty"`
}

type window struct {
	Minutes  int      `json:"windowDurationMins"`
	Used     *float64 `json:"usedPercent"`
	ResetsAt int64    `json:"resetsAt"`
}

type limits struct {
	ID        string  `json:"limitId"`
	Primary   *window `json:"primary"`
	Secondary *window `json:"secondary"`
}

type limitResponse struct {
	Single  limits            `json:"rateLimits"`
	Buckets map[string]limits `json:"rateLimitsByLimitId"`
}

func (r limitResponse) applyTo(b *balance) {
	bucket, ok := r.Buckets["codex"]
	if !ok {
		bucket = r.Single
	}
	if bucket.ID != "" && bucket.ID != "codex" {
		return
	}
	// A weekly-only plan may put its weekly window in the primary slot.
	for _, w := range []*window{bucket.Primary, bucket.Secondary} {
		if w == nil || w.Used == nil || *w.Used < 0 {
			continue
		}
		left := math.Max(0, 100-*w.Used)
		switch w.Minutes {
		case 5 * 60:
			b.FiveHour, b.FiveHourResetsAt = &left, w.ResetsAt
		case 7 * 24 * 60:
			b.Weekly, b.WeeklyResetsAt = &left, w.ResetsAt
		}
	}
}

func maskEmail(email string) string {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" {
		return ""
	}
	prefix := []rune(local)
	return string(prefix[:min(4, len(prefix))]) + "***@" + domain
}

// Codex owns the credentials. Only the child process gets the selected home.
func (p profile) command(ctx context.Context, cli, action string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, cli, action)
	if p.home != "" {
		cmd.Env = append(os.Environ(), "CODEX_HOME="+p.home)
	}
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	return cmd
}

func findCLI() string {
	if exe, err := exec.LookPath("codex.exe"); err == nil {
		return exe
	}
	// Windows npm shims point to the native executable in the platform package.
	if shim, err := exec.LookPath("codex.cmd"); err == nil {
		modules := filepath.Join(filepath.Dir(shim), "node_modules", "@openai")
		for _, pkg := range []string{"codex/node_modules/@openai/codex-win32-*", "codex-win32-*", "codex"} {
			for _, dir := range []string{"bin", "codex"} {
				pattern := filepath.Join(modules, pkg, "vendor", "*-pc-windows-msvc", dir, "codex.exe")
				if matches, _ := filepath.Glob(pattern); len(matches) > 0 {
					return matches[0]
				}
			}
		}
	}
	// Desktop installations can update the version directory between launches.
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return ""
	}
	files, _ := filepath.Glob(filepath.Join(root, "OpenAI", "Codex", "bin", "*", "codex.exe"))
	var newest string
	var modified time.Time
	for _, path := range files {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.ModTime().After(modified) {
			newest, modified = path, info.ModTime()
		}
	}
	return newest
}

type appServer struct {
	in  io.Writer
	out *bufio.Scanner
}

var errLogin = errors.New("sign in required")

// Ignore asynchronous notifications and only decode the requested response.
// Raw server messages can contain private details, so don't forward them.
func (s appServer) call(id int, method string, params any, result any) error {
	request := map[string]any{"id": id, "method": method}
	if params != nil {
		request["params"] = params
	}
	if err := json.NewEncoder(s.in).Encode(request); err != nil {
		return err
	}
	for s.out.Scan() {
		var reply struct {
			ID     int                       `json:"id"`
			Method string                    `json:"method"`
			Result json.RawMessage           `json:"result"`
			Error  *struct{ Message string } `json:"error"`
		}
		if json.Unmarshal(s.out.Bytes(), &reply) != nil || reply.Method != "" || reply.ID != id {
			continue
		}
		if reply.Error != nil {
			msg := strings.ToLower(reply.Error.Message)
			if strings.Contains(msg, "401") || strings.Contains(msg, "unauthorized") || strings.Contains(msg, "sign in") || strings.Contains(msg, "log in") {
				return errLogin
			}
			return errors.New("codex request failed")
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(reply.Result, result)
	}
	if err := s.out.Err(); err != nil {
		return err
	}
	return io.ErrUnexpectedEOF
}

func (s appServer) read(b *balance, book accountBook) error {
	params := map[string]any{"clientInfo": map[string]string{
		"name": "easy_codex_monitor", "title": "EasyCodexMonitor", "version": "1.3.0",
	}}
	if err := s.call(1, "initialize", params, nil); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(s.in, `{"method":"initialized"}`); err != nil {
		return err
	}
	var identity struct {
		Account *struct{ Type, Email, WorkspaceName string } `json:"account"`
	}
	if err := s.call(2, "account/read", map[string]bool{"refreshToken": false}, &identity); err != nil {
		return err
	}
	if identity.Account == nil {
		return errLogin
	}
	if identity.Account.Type != "chatgpt" {
		b.Error = "unsupported"
		return nil
	}
	b.identify(identity.Account.Email, identity.Account.WorkspaceName)
	if b.Name == "" {
		for _, a := range book {
			if a.Hidden && b.key == a.Key {
				// The CLI may have switched back to a removed identity.
				// Stop after identification, before fetching its quotas.
				return nil
			}
		}
	}
	var result limitResponse
	if err := s.call(3, "account/rateLimits/read", nil, &result); err != nil {
		return err
	}
	result.applyTo(b)
	if b.FiveHour == nil && b.Weekly == nil {
		b.Error = "unavailable"
	}
	return nil
}

func (b *balance) identify(email, workspace string) {
	email = strings.TrimSpace(email)
	b.Email = maskEmail(email)
	if b.Email != "" {
		b.key = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(email)+"\x00"+strings.TrimSpace(workspace))))
	}
}

func readBalance(ctx context.Context, cli string, p profile, book accountBook) balance {
	b := balance{Name: p.name}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := p.command(ctx, cli, "app-server")
	err := runAppServer(cmd, &b, book)
	switch {
	case err == nil:
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		b.Error = "timeout"
	case errors.Is(err, errLogin):
		b.Error = "login"
	default:
		b.Error = "failed"
	}
	return b
}

func runAppServer(cmd *exec.Cmd, b *balance, book accountBook) error {
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, 4<<20)
	err = (appServer{in, scanner}).read(b, book)
	in.Close()
	// Give the CLI a moment to shut down normally after stdin closes.
	stop := time.AfterFunc(1500*time.Millisecond, func() { cmd.Process.Kill() })
	cmd.Wait()
	stop.Stop()
	return err
}
