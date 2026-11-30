//go:build !harmonyos

package llm

import "os/exec"

func configureThreadBudget(_ *exec.Cmd, _ int) {}
func beginThreadBudget(_ int) func()           { return func() {} }
