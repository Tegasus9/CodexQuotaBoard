package main

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon web/mark.png --product-name CodexQuotaBoard --file-version 1.5.1 --product-version 1.5.1

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
)

func main() {
	noBrowser := flag.Bool("no-browser", false, "print the dashboard URL without opening it")
	flag.Parse()
	if err := run(*noBrowser); err != nil {
		fmt.Println("启动失败 / Startup failed", err)
		fmt.Println("按回车键退出 / Press Enter to exit")
		bufio.NewReader(os.Stdin).ReadString('\n')
		os.Exit(1)
	}
}

// Reuse existing CLI homes in place. Moving a home can invalidate its
// credential-store association. Fresh installations use the new name.
func accountRoot(local string) (string, error) {
	for _, name := range []string{"CodexQuotaBoard", "EasyCodexMonitor"} {
		root := filepath.Join(local, name, "accounts")
		info, err := os.Stat(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("账号路径不是目录 / Not an account directory: %s", root)
		}
		return root, nil
	}
	return filepath.Join(local, "CodexQuotaBoard", "accounts"), nil
}

func run(noBrowser bool) error {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return errors.New("无法定位本地应用数据目录 / LOCALAPPDATA is missing")
	}
	root, err := accountRoot(local)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	host := listener.Addr().String()
	url := "http://" + host + "/"
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	logins := &loginManager{root: root}
	server := &http.Server{
		Handler:           dashboard(host, func() snapshot { return logins.collect(ctx) }, logins.webLogin, logins.setMonitored, logins.rename),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	fmt.Printf("\n  CodexQuotaBoard\n  %s\n\n", url)
	if !noBrowser {
		go func() {
			launcher := filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe")
			if err := exec.Command(launcher, "url.dll,FileProtocolHandler", url).Run(); err != nil {
				fmt.Println("  请在浏览器中打开上方地址 / Open the URL above in your browser")
			}
		}()
	}
	go console(ctx, logins)
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
