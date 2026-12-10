//go:build harmonyos

package cmd

import (
	"context"

	"github.com/ollama/ollama/api"
)

func startApp(ctx context.Context, _ *api.Client) error {
	if err := tryAutoStartHarmonyOllamaApp(ctx); err == nil {
		return nil
	}
	return errHarmonyDirectServe
}
