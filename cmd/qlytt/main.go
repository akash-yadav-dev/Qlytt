package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qlytt/qlytt/internal/app"
	"github.com/qlytt/qlytt/internal/config"
	"github.com/qlytt/qlytt/internal/storage/sqlite"
)

var version = "dev"
var commit = "unknown"
var buildDate = "unknown"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(context.Background(), os.Args[1:], log); err != nil {
		log.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, log *slog.Logger) error {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}
	switch command {
	case "serve":
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		return app.Run(ctx, cfg, log)
	case "version":
		fmt.Printf("qlytt %s (commit %s, built %s)\n", version, commit, buildDate)
		return nil
	case "doctor":
		return doctor(ctx)
	case "backup":
		if len(args) != 1 {
			return errors.New("usage: qlytt backup <destination.db>")
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		store, err := sqlite.Open(cfg.DatabasePath)
		if err != nil {
			return err
		}
		defer store.Close()
		destination, err := filepath.Abs(args[0])
		if err != nil {
			return err
		}
		if err := store.Backup(ctx, destination); err != nil {
			return err
		}
		fmt.Println(destination)
		return nil
	case "job":
		return jobCommand(ctx, args)
	case "help", "-h", "--help":
		printHelp()
		return nil
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func jobCommand(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: qlytt job <list|get|cancel|retry> [id]")
	}
	switch args[0] {
	case "list":
		return apiRequest(ctx, http.MethodGet, "/v1/jobs", nil)
	case "get":
		if len(args) != 2 {
			return errors.New("usage: qlytt job get <id>")
		}
		return apiRequest(ctx, http.MethodGet, "/v1/jobs/"+args[1], nil)
	case "cancel", "retry":
		if len(args) != 2 {
			return fmt.Errorf("usage: qlytt job %s <id>", args[0])
		}
		return apiRequest(ctx, http.MethodPost, "/v1/jobs/"+args[1]+"/"+args[0], map[string]any{})
	default:
		return fmt.Errorf("unknown job command %q", args[0])
	}
}

func doctor(ctx context.Context) error {
	baseURL := strings.TrimRight(env("QLYTT_URL", "http://127.0.0.1:8787"), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/readyz", nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return fmt.Errorf("server not ready: %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	fmt.Println("ready")
	return nil
}

func apiRequest(ctx context.Context, method, path string, body any) error {
	baseURL := strings.TrimRight(env("QLYTT_URL", "http://127.0.0.1:8787"), "/")
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, reader)
	if err != nil {
		return err
	}
	if token := os.Getenv("QLYTT_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("server returned %s: %s", response.Status, strings.TrimSpace(string(responseBody)))
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, responseBody, "", "  ") == nil {
		fmt.Println(pretty.String())
	} else {
		fmt.Println(string(responseBody))
	}
	return nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func printHelp() {
	fmt.Print(`Qlytt background job server

Usage:
  qlytt serve
  qlytt doctor
  qlytt backup <destination.db>
  qlytt job list
  qlytt job get <id>
  qlytt job cancel <id>
  qlytt job retry <id>
  qlytt version
`)
}
