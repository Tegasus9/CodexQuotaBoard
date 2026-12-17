package main

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon web/mark.png --product-name EasyCodexMonitor --file-version 1.3.0 --product-version 1.3.0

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

func run(noBrowser bool) error {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return errors.New("无法定位本地应用数据目录 / LOCALAPPDATA is missing")
	}
	root := filepath.Join(local, "EasyCodexMonitor", "accounts")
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
		Handler:           dashboard(host, func() snapshot { return logins.collect(ctx) }, logins.add, logins.setMonitored, logins.rename),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	fmt.Printf("\n  EasyCodexMonitor\n  %s\n\n", url)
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
