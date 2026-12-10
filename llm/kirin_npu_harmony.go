//go:build harmonyos

package llm

import (
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ollama/ollama/envconfig"
)

func envLookup(env []string, key string) (string, bool) {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if strings.HasPrefix(env[i], prefix) {
			return env[i][len(prefix):], true
		}
	}
	return "", false
}

func envSetIfUnset(cmd *exec.Cmd, key, val string) {
	if val == "" {
		return
	}
	if _, ok := envLookup(cmd.Env, key); !ok {
		cmd.Env = append(cmd.Env, key+"="+val)
	}
}

func isEnvDisabled(val string) bool {
	v := strings.TrimSpace(strings.ToLower(val))
	return v == "0" || v == "false" || v == "no" || v == "off"
}

func findKirinNPUPlugin(cmd *exec.Cmd) string {
	var candidates []string
	if custom, ok := envLookup(cmd.Env, "LLAMA_KIRIN_NPU_PLUGIN"); ok && custom != "" {
		candidates = append(candidates, custom)
	}
	if cmd != nil && cmd.Path != "" {
		exeDir := filepath.Dir(cmd.Path)
		// Standard ho-ollama layout: payload/lib/ollama/llama-server -> payload/lib/libllama-kirin-npu.so
		candidates = append(candidates,
			filepath.Clean(filepath.Join(exeDir, "..", "libllama-kirin-npu.so")),
			filepath.Join(exeDir, "libllama-kirin-npu.so"),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			if abs, err := filepath.Abs(p); err == nil {
				return abs
			}
			return p
		}
	}
	return ""
}

func resolveKirinNPUCacheDir(cmd *exec.Cmd) string {
	if existing, ok := envLookup(cmd.Env, "LLAMA_KIRIN_NPU_CACHE_DIR"); ok && existing != "" {
		return existing
	}
	var candidates []string
	if modelsDir := envconfig.Models(); modelsDir != "" {
		candidates = append(candidates, filepath.Join(modelsDir, "kirin-npu-cache"))
	}
	candidates = append(candidates, filepath.Join(os.TempDir(), "kirin-npu-cache"))
	for _, dir := range candidates {
		if err := os.MkdirAll(dir, 0o755); err == nil {
			return dir
		}
	}
	return ""
}

func configureKirinNPU(cmd *exec.Cmd) {
	if runtime.GOARCH != "arm64" || cmd == nil {
		return
	}
	if val, ok := envLookup(cmd.Env, "LLAMA_KIRIN_NPU"); ok && isEnvDisabled(val) {
		return
	}
	pluginPath := findKirinNPUPlugin(cmd)
	if pluginPath == "" {
		return
	}
	cacheDir := resolveKirinNPUCacheDir(cmd)
	envSetIfUnset(cmd, "LLAMA_KIRIN_NPU", "1")
	envSetIfUnset(cmd, "LLAMA_KIRIN_NPU_PLUGIN", pluginPath)
	envSetIfUnset(cmd, "LLAMA_KIRIN_NPU_CACHE_DIR", cacheDir)
	// Keep multi-turn hybrid/recurrent server slots consistent with NPU-resident GDN state,
	// and skip redundant GPU-layer fit probing when Kirin NPU plugin is active.
	envSetIfUnset(cmd, "LLAMA_ARG_CTX_CHECKPOINTS", "0")
	envSetIfUnset(cmd, "LLAMA_ARG_CACHE_RAM", "0")
	envSetIfUnset(cmd, "LLAMA_ARG_FIT", "off")
	slog.Info("kirin-npu: configured llama-server plugin", "plugin", pluginPath, "cache_dir", cacheDir)
}
