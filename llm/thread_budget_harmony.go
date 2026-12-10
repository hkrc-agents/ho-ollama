//go:build harmonyos

package llm

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
)

var threadBudget = struct {
	sync.Mutex
	once   sync.Once
	path   string
	active map[int]int
}{active: make(map[int]int)}

func configureThreadBudget(cmd *exec.Cmd, port int) {
	threadBudget.Lock()
	defer threadBudget.Unlock()
	threadBudget.once.Do(func() {
		base := ""
		if admissionDir := os.Getenv("HARMONY_INFERENCE_ADMISSION_DIR"); filepath.IsAbs(admissionDir) {
			base = filepath.Dir(admissionDir)
		}
		dir, err := os.MkdirTemp(base, "ollama-thread-budget-")
		if err != nil {
			slog.Warn("cannot create Ollama thread budget", "error", err)
			return
		}
		threadBudget.path = filepath.Join(dir, "counts")
	})
	if threadBudget.path != "" {
		cmd.Env = append(cmd.Env, "GGML_HARMONY_SCHED=managed",
			"GGML_HARMONY_BUDGET_FILE="+threadBudget.path,
			"GGML_HARMONY_BUDGET_ID="+strconv.Itoa(port))
	}
	configureKirinNPU(cmd)
}

func publishThreadBudget() error {
	total := 0
	for _, count := range threadBudget.active {
		total += count
	}
	tmp := threadBudget.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	for port, count := range threadBudget.active {
		if _, err = fmt.Fprintf(f, "%d %d %d\n", port, count, total); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, threadBudget.path)
}

func beginThreadBudget(port int) func() {
	threadBudget.Lock()
	defer threadBudget.Unlock()
	if threadBudget.path == "" {
		return func() {}
	}
	changeThreadBudget(port, 1)
	return sync.OnceFunc(func() {
		threadBudget.Lock()
		defer threadBudget.Unlock()
		changeThreadBudget(port, -1)
	})
}

func changeThreadBudget(port, delta int) {
	threadBudget.active[port] += delta
	if threadBudget.active[port] == 0 {
		delete(threadBudget.active, port)
	}
	if err := publishThreadBudget(); err != nil {
		_ = os.Remove(threadBudget.path)
		slog.Warn("cannot publish Ollama thread budget", "error", err)
	}
}
