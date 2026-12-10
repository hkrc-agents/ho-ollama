//go:build !harmonyos

package cmd

import "context"

func handleHarmonyDirectServe(_ context.Context) (bool, error) {
	return false, nil
}

func checkHarmonyInternalSubcommand(_ string) error {
	return nil
}
