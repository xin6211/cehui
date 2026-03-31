package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"cehui/internal/probe"
	"cehui/internal/scanner"
	"cehui/internal/target"
)

type Config struct {
	CIDR        string
	Ports       string
	Timeout     time.Duration
	Concurrency int
	Output      string
	BodyLimit   int
}

func Run(ctx context.Context, cfg Config) error {
	if cfg.Concurrency <= 0 {
		return errors.New("concurrency must be greater than 0")
	}
	if cfg.Timeout <= 0 {
		return errors.New("timeout must be greater than 0")
	}
	if cfg.BodyLimit <= 0 {
		return errors.New("body-limit must be greater than 0")
	}

	ips, err := target.ExpandCIDR(cfg.CIDR)
	if err != nil {
		return fmt.Errorf("parse cidr: %w", err)
	}
	ports, err := target.ParsePorts(cfg.Ports)
	if err != nil {
		return fmt.Errorf("parse ports: %w", err)
	}

	out, cleanup, err := openOutput(cfg.Output)
	if err != nil {
		return err
	}
	defer cleanup()

	assets := make(chan probe.Asset, cfg.Concurrency)
	tasks := make(chan target.Endpoint, cfg.Concurrency)

	sc := scanner.New(scanner.Config{
		Timeout:   cfg.Timeout,
		BodyLimit: cfg.BodyLimit,
	})

	var workerWG sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			for endpoint := range tasks {
				results := sc.ScanEndpoint(ctx, endpoint)
				for _, result := range results {
					select {
					case <-ctx.Done():
						return
					case assets <- result:
					}
				}
			}
		}()
	}

	producerDone := make(chan struct{})
	go func() {
		defer close(producerDone)
		defer close(tasks)
		for _, ip := range ips {
			for _, port := range ports {
				select {
				case <-ctx.Done():
					return
				case tasks <- target.Endpoint{IP: ip, Port: port}:
				}
			}
		}
	}()

	go func() {
		<-producerDone
		workerWG.Wait()
		close(assets)
	}()

	buffered := bufio.NewWriter(out)
	defer buffered.Flush()
	encoder := json.NewEncoder(buffered)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case asset, ok := <-assets:
			if !ok {
				return nil
			}
			if err := encoder.Encode(asset); err != nil {
				return fmt.Errorf("write output: %w", err)
			}
		}
	}
}

func openOutput(path string) (io.Writer, func(), error) {
	if path == "" {
		return os.Stdout, func() {}, nil
	}

	file, err := os.Create(path)
	if err != nil {
		return nil, nil, fmt.Errorf("create output file: %w", err)
	}

	return file, func() {
		_ = file.Close()
	}, nil
}
