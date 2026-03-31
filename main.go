package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cehui/internal/app"
)

func main() {
	cfg := app.Config{}

	flag.StringVar(&cfg.CIDR, "cidr", "", "CIDR to scan, for example 192.168.1.0/24")
	flag.StringVar(&cfg.Ports, "ports", "", "Port list/range, for example 80,443,11434 or 1-1024")
	flag.DurationVar(&cfg.Timeout, "timeout", 3*time.Second, "Per-request timeout, for example 3s")
	flag.IntVar(&cfg.Concurrency, "concurrency", 200, "Concurrent workers")
	flag.StringVar(&cfg.Output, "output", "", "Output file path (default stdout)")
	flag.IntVar(&cfg.BodyLimit, "body-limit", 4096, "Max response body bytes to capture")
	flag.Parse()

	if cfg.CIDR == "" || cfg.Ports == "" {
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
