//go:build !harmonyos

package cmd

import (
	"context"
	"testing"
)

func TestServeGuardDefaultAllows(t *testing.T) {
	handled, err := handleHarmonyDirectServe(context.Background())
	if err != nil || handled {
		t.Fatalf("expected (false, nil) on non-HarmonyOS, got (%v, %v)", handled, err)
	}
	if err := checkHarmonyInternalSubcommand("runner"); err != nil {
		t.Fatalf("expected nil for runner on non-HarmonyOS, got %v", err)
	}
	if err := checkHarmonyInternalSubcommand("gpu-discover"); err != nil {
		t.Fatalf("expected nil for gpu-discover on non-HarmonyOS, got %v", err)
	}
}
