//go:build harmonyos

package llm

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestThreadBudgetRequestLifecycle(t *testing.T) {
	threadBudget.path = filepath.Join(t.TempDir(), "counts")
	t.Cleanup(func() { threadBudget.path = "" })
	a := beginThreadBudget(10001)
	b := beginThreadBudget(10002)
	c := beginThreadBudget(10001)
	t.Cleanup(a)
	t.Cleanup(b)
	t.Cleanup(c)
	check := func(expected ...string) {
		t.Helper()
		buf, err := os.ReadFile(threadBudget.path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.FieldsFunc(string(buf), func(r rune) bool { return r == '\n' })
		if len(lines) != len(expected) {
			t.Fatalf("snapshot = %q, want %v", buf, expected)
		}
		for _, line := range expected {
			if !strings.Contains(string(buf), line+"\n") {
				t.Fatalf("snapshot = %q, missing %q", buf, line)
			}
		}
	}
	check("10001 2 3", "10002 1 3")
	b()
	b()
	check("10001 2 2")
	a()
	check("10001 1 1")
	c()
	check()
}

func TestThreadBudgetConcurrentDispatch(t *testing.T) {
	threadBudget.path = filepath.Join(t.TempDir(), "counts")
	t.Cleanup(func() { threadBudget.path = "" })
	var workers sync.WaitGroup
	release := make(chan struct{})
	var dispatched sync.WaitGroup
	for i := 0; i < 12; i++ {
		port := 10001 + i%2
		dispatched.Add(1)
		workers.Add(1)
		go func() {
			defer workers.Done()
			done := beginThreadBudget(port)
			dispatched.Done()
			<-release
			done()
		}()
	}
	defer func() {
		close(release)
		workers.Wait()
		if b, err := os.ReadFile(threadBudget.path); err != nil || len(b) != 0 {
			t.Errorf("final budget = %q, error = %v", b, err)
		}
	}()
	dispatched.Wait()
	b, err := os.ReadFile(threadBudget.path)
	if err != nil || !strings.Contains(string(b), "10001 6 12\n") || !strings.Contains(string(b), "10002 6 12\n") {
		t.Fatalf("concurrent budget = %q, error = %v", b, err)
	}
}
