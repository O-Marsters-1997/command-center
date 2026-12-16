//go:build unix

package runner_test

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(input): %v", err)
	}
	return path
}

func agentScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.sh")
	// A parallel fork can inherit the write fd: https://github.com/golang/go/issues/22315
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatalf("WriteFile(agent script): %v", err)
	}
	return path
}

func logFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "run.jsonl"))
	if err != nil {
		t.Fatalf("Create(run log): %v", err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Errorf("close run log: %v", err)
		}
	})
	return f
}

func spawnConfig(t *testing.T, command ...string) runner.SpawnConfig {
	t.Helper()
	return runner.SpawnConfig{
		AgentCommand: command,
		WorktreePath: t.TempDir(),
		SettingsPath: filepath.Join(t.TempDir(), "agent.json"),
		PromptPath:   writeFile(t, "prompt"),
		LogFile:      logFile(t),
	}
}

func spawnToExit(t *testing.T, cfg runner.SpawnConfig) int {
	t.Helper()
	result, err := (runner.ProcessRunner{}).Spawn(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	exitCode, ok := (runner.ProcessRunner{}).Reap(result.Pid)
	if !ok || exitCode != 0 {
		t.Fatalf("Reap(%d) = %d, %v, want a clean exit of our own child", result.Pid, exitCode, ok)
	}
	return result.Pid
}

func readDump(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the agent never wrote its observation: %v", err)
	}
	return string(raw)
}

func TestProcessRunner_Spawn(t *testing.T) {
	t.Parallel()

	t.Run("runs the command verbatim and the agent commits in the worktree", func(t *testing.T) {
		t.Parallel()
		script, err := filepath.Abs("../../../../../testdata/agents/commits.sh")
		if err != nil {
			t.Fatalf("Abs(commits.sh): %v", err)
		}
		worktree := gittest.Init(t)
		settings := writeFile(t, "{}")
		prompt := writeFile(t, "/implement sandbox://CC-1")
		cfg := spawnConfig(t, script, worktree, settings, prompt)
		cfg.WorktreePath = worktree
		cfg.SettingsPath = settings
		cfg.PromptPath = prompt

		spawnToExit(t, cfg)

		out, err := exec.Command("git", "-C", cfg.WorktreePath, "log", "--oneline").CombinedOutput()
		if err != nil {
			t.Fatalf("git log: %v: %s", err, out)
		}
		if !strings.Contains(string(out), "commit from commits.sh") {
			t.Errorf("git log = %q, want the agent's commit", out)
		}
		if logged := readDump(t, cfg.LogFile.Name()); logged != "" {
			t.Errorf("run log = %q, want empty for an agent that writes nothing", logged)
		}
	})

	t.Run("makes the agent its own process group leader", func(t *testing.T) {
		t.Parallel()
		dump := filepath.Join(t.TempDir(), "pgid.txt")
		cfg := spawnConfig(t, agentScript(t, "ps -o pgid= -p $$ > "+dump+"\n"))

		pid := spawnToExit(t, cfg)

		got, err := strconv.Atoi(strings.TrimSpace(readDump(t, dump)))
		if err != nil {
			t.Fatalf("parse recorded pgid: %v", err)
		}
		if got != pid {
			t.Errorf("Spawn() pgid = %d, want the leader's own pid %d", got, pid)
		}
	})

	t.Run("runs in the worktree", func(t *testing.T) {
		t.Parallel()
		dump := filepath.Join(t.TempDir(), "pwd.txt")
		cfg := spawnConfig(t, agentScript(t, "pwd > "+dump+"\n"))

		spawnToExit(t, cfg)

		want, err := filepath.EvalSymlinks(cfg.WorktreePath)
		if err != nil {
			t.Fatalf("EvalSymlinks(worktree): %v", err)
		}
		got, err := filepath.EvalSymlinks(strings.TrimSpace(readDump(t, dump)))
		if err != nil {
			t.Fatalf("EvalSymlinks(dump): %v", err)
		}
		if got != want {
			t.Errorf("Spawn() ran in %q, want the worktree %q", got, want)
		}
	})

	t.Run("applies the Argv and Environ hooks", func(t *testing.T) {
		t.Parallel()
		dump := filepath.Join(t.TempDir(), "out.txt")
		script := agentScript(t, `printf '%s %s' "$1" "$HOOKED" > `+dump+"\n")
		r := runner.ProcessRunner{
			Argv:    func(runner.SpawnConfig) []string { return []string{script, "hooked-arg"} },
			Environ: func(environ []string) []string { return append(environ, "HOOKED=hooked-env") },
		}

		result, err := r.Spawn(t.Context(), spawnConfig(t, "ignored"))
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		if code, ok := r.Reap(result.Pid); !ok || code != 0 {
			t.Fatalf("Reap(%d) = %d, %v, want a clean exit", result.Pid, code, ok)
		}

		if got, want := readDump(t, dump), "hooked-arg hooked-env"; got != want {
			t.Errorf("Spawn() agent saw %q, want %q", got, want)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			runner runner.ProcessRunner
			config runner.SpawnConfig
		}{
			{name: "empty agent command", config: runner.SpawnConfig{WorktreePath: t.TempDir()}},
			{
				name:   "a command that builds an empty argv",
				runner: runner.ProcessRunner{Argv: func(runner.SpawnConfig) []string { return nil }},
				config: runner.SpawnConfig{AgentCommand: []string{"x"}, WorktreePath: t.TempDir()},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if _, err := tt.runner.Spawn(t.Context(), tt.config); err == nil {
					t.Errorf("Spawn(%q) error = nil, want one", tt.config.AgentCommand)
				}
			})
		}
	})
}

type processTable map[int]runner.Process

func (p processTable) Lookup(pid int) (runner.Process, bool, error) {
	proc, ok := p[pid]
	return proc, ok, nil
}

type unreadableTable struct{}

var errTable = errors.New("process table unreadable")

func (unreadableTable) Lookup(int) (runner.Process, bool, error) {
	return runner.Process{}, false, errTable
}

func startRealProcess(t *testing.T) (pid int, startedAt time.Time) {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start real process: %v", err)
	}
	startedAt = time.Now()
	t.Cleanup(func() {
		if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Errorf("Kill(sleep): %v", err)
		}
		if err := cmd.Wait(); err != nil {
			if _, ok := errors.AsType[*exec.ExitError](err); !ok {
				t.Errorf("Wait(sleep): %v", err)
			}
		}
	})
	return cmd.Process.Pid, startedAt
}

func TestProcessRunner_Liveness(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)
	const pid = 4242

	tests := []struct {
		name      string
		table     processTable
		wantStart time.Time
		want      bool
	}{
		{
			name:      "running with a matching start time",
			table:     processTable{pid: {Elapsed: time.Minute}},
			wantStart: now.Add(-time.Minute),
			want:      true,
		},
		{
			name:      "start time within the pid-reuse tolerance",
			table:     processTable{pid: {Elapsed: time.Minute}},
			wantStart: now.Add(-time.Minute + 5*time.Second),
			want:      true,
		},
		{
			name:      "start time past the pid-reuse tolerance reads as a reused pid",
			table:     processTable{pid: {Elapsed: time.Minute}},
			wantStart: now.Add(-time.Minute + 6*time.Second),
			want:      false,
		},
		{
			name:      "zombie",
			table:     processTable{pid: {Zombie: true}},
			wantStart: now,
			want:      false,
		},
		{
			name:      "not in the table",
			table:     processTable{},
			wantStart: now,
			want:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := runner.ProcessRunner{Processes: tt.table}

			got, err := r.Liveness(pid, tt.wantStart, now)
			if err != nil {
				t.Fatalf("Liveness() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Liveness(%d, %s, %s) = %v, want %v", pid, tt.wantStart, now, got, tt.want)
			}
		})
	}

	t.Run("an unreadable table is an error", func(t *testing.T) {
		t.Parallel()
		r := runner.ProcessRunner{Processes: unreadableTable{}}

		if _, err := r.Liveness(pid, now, now); !errors.Is(err, errTable) {
			t.Errorf("Liveness() error = %v, want %v", err, errTable)
		}
	})

	t.Run("ps reads a running process as alive", func(t *testing.T) {
		t.Parallel()
		pid, startedAt := startRealProcess(t)

		alive, err := (runner.ProcessRunner{}).Liveness(pid, startedAt, time.Now())
		if err != nil {
			t.Fatalf("Liveness() error = %v", err)
		}
		if !alive {
			t.Errorf("Liveness(%d) = false, want true for a running process", pid)
		}
	})

	t.Run("ps reads a reaped pid as dead", func(t *testing.T) {
		t.Parallel()
		cmd := exec.Command("/bin/sh", "-c", "exit 0")
		if err := cmd.Run(); err != nil {
			t.Fatalf("Run(exit 0): %v", err)
		}
		pid := cmd.Process.Pid

		alive, err := (runner.ProcessRunner{}).Liveness(pid, time.Now(), time.Now())
		if err != nil {
			t.Fatalf("Liveness() error = %v", err)
		}
		if alive {
			t.Errorf("Liveness(%d) = true, want false for a reaped child", pid)
		}
	})
}

type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time { return c.now }

func (c *steppingClock) After(d time.Duration) <-chan time.Time {
	c.now = c.now.Add(d)
	fired := make(chan time.Time, 1)
	fired <- c.now
	return fired
}

func spawnReady(t *testing.T, r runner.ProcessRunner, body string) (pid int, readyLine string) {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe: %v", err)
	}
	t.Cleanup(func() {
		if err := read.Close(); err != nil {
			t.Errorf("close pipe: %v", err)
		}
	})
	cfg := runner.SpawnConfig{AgentCommand: []string{agentScript(t, body)}, WorktreePath: t.TempDir(), LogFile: write}
	result, err := r.Spawn(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	if err := write.Close(); err != nil {
		t.Fatalf("close pipe writer: %v", err)
	}
	line, err := bufio.NewReader(read).ReadString('\n')
	if err != nil {
		t.Fatalf("read the agent's ready line: %v", err)
	}
	return result.Pid, strings.TrimSpace(line)
}

func running(t *testing.T, pid int) bool {
	t.Helper()
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	stat := strings.TrimSpace(string(out))
	return err == nil && stat != "" && !strings.HasPrefix(stat, "Z")
}

func TestProcessRunner_Cancel(t *testing.T) {
	t.Parallel()

	t.Run("SIGTERM ends the leader and its child", func(t *testing.T) {
		t.Parallel()
		r := runner.ProcessRunner{}
		pgid, line := spawnReady(t, r, "sleep 300 &\necho $!\nwait\n")
		child, err := strconv.Atoi(line)
		if err != nil {
			t.Fatalf("parse child pid %q: %v", line, err)
		}

		if err := r.Cancel(pgid); err != nil {
			t.Fatalf("Cancel(%d) error = %v", pgid, err)
		}

		if code, ok := r.Reap(pgid); !ok || code != 128+int(syscall.SIGTERM) {
			t.Errorf("Reap(%d) after Cancel = %d, %v, want %d, true", pgid, code, ok, 128+int(syscall.SIGTERM))
		}
		if running(t, child) {
			t.Errorf("child %d still running after Cancel(%d)", child, pgid)
		}
	})

	t.Run("a group that ignores SIGTERM is killed once the deadline passes", func(t *testing.T) {
		t.Parallel()
		r := runner.ProcessRunner{Clock: &steppingClock{now: time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)}}
		pgid, _ := spawnReady(t, r, "trap '' TERM\necho ready\nwhile :; do sleep 1; done\n")

		if err := r.Cancel(pgid); err != nil {
			t.Fatalf("Cancel(%d) error = %v", pgid, err)
		}

		if code, ok := r.Reap(pgid); !ok || code != 128+int(syscall.SIGKILL) {
			t.Errorf("Reap(%d) after Cancel = %d, %v, want %d, true", pgid, code, ok, 128+int(syscall.SIGKILL))
		}
	})
}

func TestProcessRunner(t *testing.T) {
	t.Parallel()
	runnertest.RunContract(t, func(*testing.T) runner.Runner { return runner.ProcessRunner{} })
}

func TestPS_Lookup(t *testing.T) {
	t.Run("a pid that no longer exists is not found", func(t *testing.T) {
		cmd := exec.Command("true")
		if err := cmd.Run(); err != nil {
			t.Fatalf("Run(true): %v", err)
		}
		pid := cmd.Process.Pid

		_, found, err := (runner.PS{}).Lookup(pid)
		if err != nil || found {
			t.Errorf("Lookup(%d) = found %v, err %v, want not found and no error", pid, found, err)
		}
	})

	t.Run("a ps that cannot run is an error", func(t *testing.T) {
		t.Setenv("PATH", "")

		_, found, err := (runner.PS{}).Lookup(os.Getpid())
		if err == nil || found {
			t.Errorf("Lookup(self) without ps = found %v, err %v, want an error", found, err)
		}
	})
}

func TestProcessRunner_Reap(t *testing.T) {
	t.Parallel()

	t.Run("returns our child's exit code", func(t *testing.T) {
		t.Parallel()
		r := runner.ProcessRunner{}
		res, err := r.Spawn(t.Context(), runner.SpawnConfig{
			AgentCommand: []string{"/bin/sh", "-c", "exit 3"}, WorktreePath: t.TempDir(),
		})
		if err != nil {
			t.Fatalf("Spawn(exit 3) error = %v", err)
		}

		code, ok := r.Reap(res.Pid)
		if !ok || code != 3 {
			t.Errorf("Reap(%d) = %d, %v, want 3, true", res.Pid, code, ok)
		}
	})

	t.Run("OnExit runs when the child exits", func(t *testing.T) {
		t.Parallel()
		exited := make(chan struct{})
		_, err := (runner.ProcessRunner{}).Spawn(t.Context(), runner.SpawnConfig{
			AgentCommand: []string{"/bin/sh", "-c", "exit 0"}, WorktreePath: t.TempDir(),
			OnExit: func() { close(exited) },
		})
		if err != nil {
			t.Fatalf("Spawn(exit 0) error = %v", err)
		}
		select {
		case <-exited:
		case <-time.After(10 * time.Second):
			t.Fatal("OnExit not called within 10s of the child exiting")
		}
	})

	t.Run("a pid that is not our child", func(t *testing.T) {
		t.Parallel()
		if _, ok := (runner.ProcessRunner{}).Reap(1); ok {
			t.Error("Reap(1) ok = true, want false")
		}
	})
}
