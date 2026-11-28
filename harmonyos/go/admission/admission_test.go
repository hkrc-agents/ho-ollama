package admission

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRequestLease(t *testing.T) {
	old := foreground
	foreground = func() bool { return true }
	defer func() { foreground = old }()
	for _, reply := range []string{"ok\n", "deny\n"} {
		t.Run(strings.TrimSpace(reply), func(t *testing.T) {
			dir := t.TempDir()
			done := make(chan struct{})
			go func() {
				defer close(done)
				until := time.After(2 * time.Second)
				for {
					files, _ := filepath.Glob(filepath.Join(dir, "*.req"))
					if len(files) > 0 {
						data, e := os.ReadFile(files[0])
						if e != nil || len(strings.Fields(string(data))) != 2 {
							return
						}
						_ = os.WriteFile(strings.TrimSuffix(files[0], ".req")+".ack", []byte(reply), 0600)
						return
					}
					select {
					case <-until:
						return
					case <-time.After(time.Millisecond):
					}
				}
			}()
			release, err := Acquire(context.Background(), dir)
			<-done
			if reply == "ok\n" {
				if err != nil {
					t.Fatal(err)
				}
				f, _ := filepath.Glob(filepath.Join(dir, "*.req"))
				if len(f) != 1 {
					t.Fatal("lease released before inference completed")
				}
				release()
				release()
			} else if err == nil {
				release()
				t.Fatal("denial did not stop inference")
			}
			files, _ := os.ReadDir(dir)
			if len(files) != 0 {
				t.Fatalf("leaked lease: %v", files)
			}
		})
	}
}
func TestCancellationAndMissingHost(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Acquire(ctx, dir); err == nil {
		t.Fatal("cancelled request admitted")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("cancelled lease leaked")
	}
	if _, err := Acquire(context.Background(), filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing host silently bypassed")
	}
	release, err := Acquire(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	release()
	if _, err := Acquire(context.Background(), "relative"); err == nil {
		t.Fatal("relative path accepted")
	}
}

func TestHostAckDoesNotBypassBackgroundPlacement(t *testing.T) {
	visited := make(chan struct{}, 1)
	old := foreground
	foreground = func() bool {
		select {
		case visited <- struct{}{}:
		default:
		}
		return false
	}
	defer func() { foreground = old }()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan bool, 1)
	go func() {
		for {
			files, _ := filepath.Glob(filepath.Join(dir, "*.req"))
			if len(files) > 0 {
				_ = os.WriteFile(strings.TrimSuffix(files[0], ".req")+".ack", []byte("ok\n"), 0600)
				observed := false
				select {
				case <-visited:
					observed = true
				case <-time.After(2 * time.Second):
				}
				cancel()
				done <- observed
				return
			}
			select {
			case <-ctx.Done():
				done <- false
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	release, err := Acquire(ctx, dir)
	observed := <-done
	if err == nil {
		release()
		t.Fatal("background process admitted solely on host ACK")
	}
	if !observed {
		t.Fatal("placement was never checked after host ACK")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("background denial leaked files")
	}
}
