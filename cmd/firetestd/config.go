package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
)

type config struct {
	addr      string
	dataDir   string
	selfCheck bool
}

func parseConfig() (config, error) {
	defaultAddr := "127.0.0.1:19081"
	if p := os.Getenv("PORT"); p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return config{}, fmt.Errorf("PORT 必须是 1-65535 的端口号")
		}
		defaultAddr = net.JoinHostPort("127.0.0.1", p)
	}
	var c config
	flag.StringVar(&c.addr, "addr", defaultAddr, "HTTP 监听地址")
	flag.StringVar(&c.dataDir, "data-dir", "./firetest-data", "事件与封存数据目录")
	flag.BoolVar(&c.selfCheck, "self-check", false, "运行完整回环自检后退出")
	flag.Parse()
	if err := validateAddress(c.addr); err != nil {
		return config{}, err
	}
	return c, nil
}

func validateAddress(addr string) error {
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("-addr 无效: %w", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("-addr 端口必须为 1-65535")
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("-addr 必须绑定回环地址")
		}
	}
	return nil
}
