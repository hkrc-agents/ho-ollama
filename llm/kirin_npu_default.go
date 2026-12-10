//go:build !harmonyos

package llm

import "os/exec"

func configureKirinNPU(_ *exec.Cmd) {}
