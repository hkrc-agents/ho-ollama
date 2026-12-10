//go:build harmonyos

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/envconfig"
)

const harmonyManagedServeEnv = "OLLAMA_HARMONY_MANAGED_SERVE"

var (
	errHarmonyDirectServe = errors.New("Ollama app is not running; please open the Ollama app to start the background service")

	readSelfExe      = defaultReadSelfExe
	readParentExe    = defaultReadParentExe
	harmonyHeartbeat = defaultHarmonyHeartbeat
	harmonyLaunchApp = defaultHarmonyLaunchApp
	harmonyWaitReady = 8 * time.Second
	harmonyPollStep  = 250 * time.Millisecond
)

func resolveProcExe(linkPath string) (string, error) {
	target, err := os.Readlink(linkPath)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = resolved
	}
	return filepath.Clean(target), nil
}

func defaultReadSelfExe() (string, error) {
	return resolveProcExe("/proc/self/exe")
}

func defaultReadParentExe() (string, error) {
	ppid := os.Getppid()
	if ppid <= 1 {
		return "", errors.New("no valid parent process")
	}
	return resolveProcExe(fmt.Sprintf("/proc/%d/exe", ppid))
}

func isSiblingExecutable(selfExe, parentExe string, allowedBaseNames ...string) bool {
	if selfExe == "" || parentExe == "" {
		return false
	}
	selfClean := filepath.Clean(selfExe)
	parentClean := filepath.Clean(parentExe)
	if !filepath.IsAbs(selfClean) || !filepath.IsAbs(parentClean) {
		return false
	}
	if filepath.Dir(selfClean) != filepath.Dir(parentClean) {
		return false
	}
	parentBase := filepath.Base(parentClean)
	for _, allowed := range allowedBaseNames {
		if parentBase == allowed {
			return true
		}
	}
	return false
}

func checkHarmonyManagedServe() error {
	if os.Getenv(harmonyManagedServeEnv) != "1" {
		return errHarmonyDirectServe
	}
	selfExe, err := readSelfExe()
	if err != nil {
		return errHarmonyDirectServe
	}
	parentExe, err := readParentExe()
	if err != nil {
		return errHarmonyDirectServe
	}
	if !isSiblingExecutable(selfExe, parentExe, "ollama-app") {
		return errHarmonyDirectServe
	}
	return nil
}

func isLocalOllamaHost() bool {
	h := envconfig.Host()
	if h == nil {
		return true
	}
	host := h.Hostname()
	if host == "" || host == "localhost" || host == "0.0.0.0" || host == "::" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

func defaultHarmonyHeartbeat(ctx context.Context) error {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return err
	}
	probeCtx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()
	return client.Heartbeat(probeCtx)
}

func harmonyCandidateBundles() []string {
	if custom := strings.TrimSpace(os.Getenv("OLLAMA_HARMONY_BUNDLE")); custom != "" {
		return []string{custom}
	}
	return []string{"com.pico.ollama", "com.hkrc.deviceprobe"}
}

func defaultHarmonyLaunchApp(ctx context.Context) error {
	if !isLocalOllamaHost() {
		return errors.New("remote OLLAMA_HOST configured")
	}
	aaPath, err := exec.LookPath("aa")
	if err != nil {
		if _, statErr := os.Stat("/system/bin/aa"); statErr == nil {
			aaPath = "/system/bin/aa"
		} else {
			return err
		}
	}
	var lastErr error
	for _, bundle := range harmonyCandidateBundles() {
		runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		out, err := exec.CommandContext(runCtx, aaPath, "start", "-a", "EntryAbility", "-b", bundle).CombinedOutput()
		cancel()
		if err == nil && !strings.Contains(strings.ToLower(string(out)), "error:") {
			return nil
		}
		if err != nil {
			lastErr = fmt.Errorf("%s: %w (%s)", bundle, err, strings.TrimSpace(string(out)))
		} else {
			lastErr = fmt.Errorf("%s: %s", bundle, strings.TrimSpace(string(out)))
		}
	}
	if lastErr == nil {
		return errors.New("no HarmonyOS Ollama bundle found")
	}
	return lastErr
}

func tryAutoStartHarmonyOllamaApp(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := harmonyLaunchApp(ctx); err != nil {
		return err
	}
	deadline := time.Now().Add(harmonyWaitReady)
	for {
		if harmonyHeartbeat(ctx) == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("timed out waiting for Ollama app service")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(harmonyPollStep):
		}
	}
}

// handleHarmonyDirectServe intercepts direct CLI `ollama serve` on HarmonyOS.
// When spawned by the sibling `ollama-app` with OLLAMA_HARMONY_MANAGED_SERVE=1,
// it returns (false, nil) so the managed background server runs normally.
// Otherwise, it checks if the Ollama app is already running, tries to launch
// the app if permitted, or asks the user to open the Ollama app manually.
func handleHarmonyDirectServe(ctx context.Context) (bool, error) {
	if checkHarmonyManagedServe() == nil {
		return false, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	host := envconfig.Host().String()
	if harmonyHeartbeat(ctx) == nil {
		fmt.Printf("Ollama app is already running (serving at %s).\n", host)
		return true, nil
	}
	if err := tryAutoStartHarmonyOllamaApp(ctx); err == nil {
		fmt.Printf("Started Ollama app (serving at %s).\n", host)
		return true, nil
	}
	return true, errHarmonyDirectServe
}

func checkHarmonyInternalSubcommand(name string) error {
	selfExe, err := readSelfExe()
	if err != nil {
		return fmt.Errorf("ollama %s is an internal subcommand and cannot be started directly from the command line on HarmonyOS; please open the Ollama app to start the background service", name)
	}
	parentExe, err := readParentExe()
	if err != nil {
		return fmt.Errorf("ollama %s is an internal subcommand and cannot be started directly from the command line on HarmonyOS; please open the Ollama app to start the background service", name)
	}
	if !isSiblingExecutable(selfExe, parentExe, "ollama", "ollama-app") {
		return fmt.Errorf("ollama %s is an internal subcommand and cannot be started directly from the command line on HarmonyOS; please open the Ollama app to start the background service", name)
	}
	return nil
}
