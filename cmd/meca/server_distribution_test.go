//go:build server && !tui

// Purpose: Verify API-only executable help, early mode rejection and noninteractive installation.
// Pattern: Isolated executable boundary tests.
// Usage: go test -tags=godbus_no_tcp,server ./cmd/meca -run TestServerDistribution.
// Related: cmd/meca/executable_test.go, cmd/meca/install_server.go, internal/commands/startup/server.go.
package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

func TestServerDistributionExecutable(t *testing.T) {
	binary := testExecutable(t)
	home, project := t.TempDir(), t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	run := func(args ...string) (string, error) {
		command := exec.CommandContext(ctx, binary, args...)
		command.Dir = project
		command.Env = append(os.Environ(), "HOME="+home)
		body, err := command.CombinedOutput()
		return string(body), err
	}
	help, err := run("--help")
	if err != nil || !strings.Contains(help, "M.E.CA (server)") || !strings.Contains(help, "--protocol sse|socket|grpc") {
		t.Fatal("server help:", help, err)
	}
	for _, unavailable := range []string{"--print", "--ui", "meca resume", "--export", "--diagnose"} {
		if strings.Contains(help, unavailable) {
			t.Fatal("server advertises unavailable command:", unavailable)
		}
	}
	for _, args := range [][]string{nil, {"resume"}, {"--print", "hello"}, {"--mode", "json", "hello"}, {"--export", "--session", "example"}, {"--diagnose"}, {"--server", "--ui"}, {"--server", "--ui=false"}} {
		if output, err := run(args...); err == nil || !strings.Contains(output, "distribution") {
			t.Fatalf("unsupported invocation %v: %s %v", args, output, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".meca")); !os.IsNotExist(err) {
		t.Fatal("unsupported invocation initialized state", err)
	}
}

func TestServerDistributionInstallDoesNotLaunchShell(t *testing.T) {
	binary := testExecutable(t)
	home := t.TempDir()
	shell := filepath.Join(t.TempDir(), "sh")
	if err := os.WriteFile(shell, []byte("#!/bin/sh\nprintf 'UNEXPECTED_LOGIN_SHELL\\n'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, binary, "install")
	command.Env = append(os.Environ(), "HOME="+home, "SHELL="+shell, "PATH=/usr/bin:/bin")
	terminal, err := pty.Start(command)
	if err != nil {
		t.Fatal(err)
	}
	defer terminal.Close()
	body, _ := io.ReadAll(terminal)
	if err := command.Wait(); err != nil {
		t.Fatalf("server installation: %s %v", body, err)
	}
	if strings.Contains(string(body), "UNEXPECTED_LOGIN_SHELL") || !strings.Contains(string(body), "--server") {
		t.Fatal("server installation launched a shell or omitted startup guidance", string(body))
	}
}
