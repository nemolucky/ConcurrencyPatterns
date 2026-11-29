package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	binary := filepath.Join(t.TempDir(), "wordcount"+suffix)
	goTool := filepath.Join(runtime.GOROOT(), "bin", "go"+suffix)

	buildCtx, cancelBuild := context.WithTimeout(t.Context(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildCtx, goTool, "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	files := t.TempDir()
	first := writeFixture(t, files, "first.txt", "go go channels")
	nested := writeFixture(t, files, filepath.Join("nested", "notes.txt"), "  один\tдва\nтри  ")
	emptyFile := writeFixture(t, files, filepath.Join("nested", "deep", "empty.txt"), "")
	writeFixture(t, files, filepath.Join("nested", "ignored.md"), "should never count")
	emptyDir := t.TempDir()
	badFileDir := t.TempDir()
	writeFixture(t, badFileDir, "good.txt", "go channels")
	writeFixture(t, badFileDir, "long-token.txt", strings.Repeat("x", 128*1024))

	fileCounts := []string{first + ": 3", nested + ": 3", emptyFile + ": 0"}
	slices.Sort(fileCounts)

	tests := []struct {
		name      string
		args      []string
		wantCode  int
		wantTotal string
		wantFiles []string
		wantError string
	}{
		{name: "one worker", args: []string{"-dir", files, "-workers", "1"}, wantTotal: "TOTAL: 6", wantFiles: fileCounts},
		{name: "several workers", args: []string{"-dir", files, "-workers", "4"}, wantTotal: "TOTAL: 6", wantFiles: fileCounts},
		{name: "empty folder", args: []string{"-dir", emptyDir}, wantTotal: "TOTAL: 0"},
		{name: "missing folder", args: []string{"-dir", filepath.Join(files, "missing")}, wantCode: 1, wantError: "проверка папки"},
		{name: "file as folder", args: []string{"-dir", first}, wantCode: 1, wantError: "ожидается папка"},
		{name: "missing dir flag", wantCode: 2, wantError: "Укажи -dir"},
		{name: "zero workers", args: []string{"-dir", files, "-workers", "0"}, wantCode: 2, wantError: "-workers больше нуля"},
		{name: "read error", args: []string{"-dir", badFileDir}, wantCode: 1, wantError: "token too long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary, tt.args...)
			stdout, err := cmd.Output()
			if ctx.Err() != nil {
				t.Fatalf("CLI did not finish: %v", ctx.Err())
			}

			code := 0
			var stderr string
			if err != nil {
				exit, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("run CLI: %v", err)
				}
				code, stderr = exit.ExitCode(), string(exit.Stderr)
			}
			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d; stdout = %q; stderr = %q", code, tt.wantCode, stdout, stderr)
			}
			if tt.wantCode != 0 {
				if len(stdout) != 0 || !strings.Contains(stderr, tt.wantError) {
					t.Fatalf("stdout = %q; stderr = %q, want error containing %q and no results", stdout, stderr, tt.wantError)
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(string(stdout)), "\n")
			if total := lines[len(lines)-1]; total != tt.wantTotal {
				t.Fatalf("total = %q, want %q; stdout = %q", total, tt.wantTotal, stdout)
			}
			gotFiles := lines[:len(lines)-1]
			slices.Sort(gotFiles)
			if !slices.Equal(gotFiles, tt.wantFiles) {
				t.Fatalf("file counts = %q, want %q", gotFiles, tt.wantFiles)
			}
		})
	}
}

func writeFixture(t *testing.T, root, name, text string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
