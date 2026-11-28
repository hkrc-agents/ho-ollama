// Package admission implements the private HAP inference lease protocol.
package admission

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const Environment = "HARMONY_INFERENCE_ADMISSION_DIR"

func startTicks() (string, error) {
	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return "", err
	}
	end := strings.LastIndexByte(string(b), ')')
	if end < 0 {
		return "", errors.New("invalid process identity")
	}
	f := strings.Fields(string(b)[end+1:])
	if len(f) < 20 {
		return "", errors.New("short process identity")
	}
	if _, err := strconv.ParseUint(f[19], 10, 64); err != nil {
		return "", err
	}
	return f[19], nil
}

var foreground = func() bool {
	b, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.SplitN(line, ":", 3)
		if len(f) == 3 && f[1] == "cpuset" && (f[2] == "/foreground-app" || f[2] == "/top-app") {
			return true
		}
	}
	return false
}

// Acquire is opt-in via an application-owned directory. The returned release
// must run after streaming has finished, including cancellation and errors.
func Acquire(ctx context.Context, directory string) (func(), error) {
	if directory == "" {
		return func() {}, nil
	}
	if !filepath.IsAbs(directory) {
		return nil, errors.New("admission directory must be absolute")
	}
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	base := filepath.Join(directory, hex.EncodeToString(nonce))
	req, ack := base+".req", base+".ack"
	cleanup := func() { _ = os.Remove(req); _ = os.Remove(ack); _ = os.Remove(base + ".tmp") }
	ticks, err := startTicks()
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(base+".tmp", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	_, err = fmt.Fprintf(f, "%d %s\n", os.Getpid(), ticks)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := os.Rename(base+".tmp", req); err != nil {
		cleanup()
		return nil, err
	}
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	poll := time.NewTicker(10 * time.Millisecond)
	defer poll.Stop()
	granted := false
	for {
		if err := ctx.Err(); err != nil {
			cleanup()
			return nil, err
		}
		if !granted {
			b, e := os.ReadFile(ack)
			if e == nil {
				if string(b) != "ok\n" {
					cleanup()
					return nil, errors.New("HAP denied foreground inference")
				}
				granted = true
			} else if !os.IsNotExist(e) {
				cleanup()
				return nil, e
			}
		}
		if granted && foreground() {
			return cleanup, nil
		}
		select {
		case <-ctx.Done():
			cleanup()
			return nil, ctx.Err()
		case <-timeout.C:
			cleanup()
			return nil, errors.New("HAP inference admission timed out")
		case <-poll.C:
		}
	}
}
