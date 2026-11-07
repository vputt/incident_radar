// Package main implements the Incident Radar CLI application
package main

import (
	"context"
	"net/http"
	"os"
	"time"
)

const httpClientTimeout = 30 * time.Second

func main() {
	client := &http.Client{
		Timeout: httpClientTimeout,
	}
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, client))
}
