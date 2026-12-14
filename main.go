package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"shellport/internal/api"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var bind, dir string
	var port int
	for _, name := range []string{"bind", "b"} {
		flag.StringVar(&bind, name, "127.0.0.1", "Listening IP address")
	}
	for _, name := range []string{"port", "p"} {
		flag.IntVar(&port, name, 18080, "HTTP port")
	}
	for _, name := range []string{"dir", "d"} {
		flag.StringVar(&dir, name, ".", "Upload directory")
	}
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.BoolVar(&showVersion, "v", false, "Print version and exit")
	flag.Parse()
	if showVersion {
		fmt.Println("ShellPort", version)
		return nil
	}
	if flag.NArg() != 0 || net.ParseIP(bind) == nil || port < 0 || port > 65535 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address := net.JoinHostPort(bind, strconv.Itoa(port))
	return api.Serve(ctx, address, dir, version)
}
