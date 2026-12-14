package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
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
	timeout := flag.Duration("timeout", 0, "Maximum runtime per command, e.g. 30m (0 disables)")
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.BoolVar(&showVersion, "V", false, "Print version and exit")
	var verbose bool
	for _, name := range []string{"verbose", "v"} {
		flag.BoolVar(&verbose, name, false, "Log commands without the 120-character limit")
	}
	flag.Parse()
	if *timeout < 0 {
		return fmt.Errorf("--timeout cannot be negative")
	}
	if showVersion {
		fmt.Println("ShellPort", version)
		return nil
	}
	if flag.NArg() != 0 || net.ParseIP(bind) == nil || port < 0 || port > 65535 {
		flag.Usage()
		os.Exit(2)
	}
	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address := net.JoinHostPort(bind, strconv.Itoa(port))
	return api.Serve(ctx, address, dir, version, *timeout)
}
