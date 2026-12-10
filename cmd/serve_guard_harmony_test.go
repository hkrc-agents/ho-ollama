//go:build harmonyos

package cmd

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func withMockProcExes(t *testing.T, selfFn, parentFn func() (string, error)) {
	t.Helper()
	origSelf, origParent := readSelfExe, readParentExe
	readSelfExe = selfFn
	readParentExe = parentFn
	t.Cleanup(func() {
		readSelfExe = origSelf
		readParentExe = origParent
	})
}

func TestCheckHarmonyManagedServe(t *testing.T) {
	const (
		hnpDir     = "/data/service/hnp/ollama.org/ollama_1.0/bin"
		selfBinary = hnpDir + "/ollama"
		appBinary  = hnpDir + "/ollama-app"
	)

	tests := []struct {
		name      string
		envVal    string
		selfExe   string
		selfErr   error
		parentExe string
		parentErr error
		wantErr   bool
	}{
		{
			name:      "allowed sibling ollama-app with env",
			envVal:    "1",
			selfExe:   selfBinary,
			parentExe: appBinary,
			wantErr:   false,
		},
		{
			name:      "denied missing env even with sibling ollama-app",
			envVal:    "",
			selfExe:   selfBinary,
			parentExe: appBinary,
			wantErr:   true,
		},
		{
			name:      "denied wrong env value",
			envVal:    "true",
			selfExe:   selfBinary,
			parentExe: appBinary,
			wantErr:   true,
		},
		{
			name:      "denied shell parent with forged env",
			envVal:    "1",
			selfExe:   selfBinary,
			parentExe: "/system/bin/sh",
			wantErr:   true,
		},
		{
			name:      "denied same name ollama-app in different directory",
			envVal:    "1",
			selfExe:   selfBinary,
			parentExe: "/tmp/ollama-app",
			wantErr:   true,
		},
		{
			name:      "denied sibling ollama as parent",
			envVal:    "1",
			selfExe:   selfBinary,
			parentExe: selfBinary,
			wantErr:   true,
		},
		{
			name:      "denied parent exe read error",
			envVal:    "1",
			selfExe:   selfBinary,
			parentErr: errors.New("permission denied"),
			wantErr:   true,
		},
		{
			name:      "denied self exe read error",
			envVal:    "1",
			selfErr:   errors.New("enoent"),
			parentExe: appBinary,
			wantErr:   true,
		},
		{
			name:      "denied relative parent path",
			envVal:    "1",
			selfExe:   selfBinary,
			parentExe: "ollama-app",
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(harmonyManagedServeEnv, tc.envVal)
			withMockProcExes(
				t,
				func() (string, error) { return tc.selfExe, tc.selfErr },
				func() (string, error) { return tc.parentExe, tc.parentErr },
			)
			err := checkHarmonyManagedServe()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), "open the Ollama app") {
					t.Fatalf("expected actionable guidance error, got %q", err.Error())
				}
			} else if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestCheckHarmonyInternalSubcommand(t *testing.T) {
	const (
		hnpDir     = "/data/service/hnp/ollama.org/ollama_1.0/bin"
		selfBinary = hnpDir + "/ollama"
		appBinary  = hnpDir + "/ollama-app"
	)

	tests := []struct {
		name      string
		subcmd    string
		selfExe   string
		selfErr   error
		parentExe string
		parentErr error
		wantErr   bool
	}{
		{
			name:      "runner allowed from sibling ollama",
			subcmd:    "runner",
			selfExe:   selfBinary,
			parentExe: selfBinary,
			wantErr:   false,
		},
		{
			name:      "gpu-discover allowed from sibling ollama",
			subcmd:    "gpu-discover",
			selfExe:   selfBinary,
			parentExe: selfBinary,
			wantErr:   false,
		},
		{
			name:      "gpu-discover allowed from sibling ollama-app",
			subcmd:    "gpu-discover",
			selfExe:   selfBinary,
			parentExe: appBinary,
			wantErr:   false,
		},
		{
			name:      "runner denied from shell",
			subcmd:    "runner",
			selfExe:   selfBinary,
			parentExe: "/system/bin/sh",
			wantErr:   true,
		},
		{
			name:      "gpu-discover denied from shell",
			subcmd:    "gpu-discover",
			selfExe:   selfBinary,
			parentExe: "/system/bin/sh",
			wantErr:   true,
		},
		{
			name:      "runner denied from fake ollama in another dir",
			subcmd:    "runner",
			selfExe:   selfBinary,
			parentExe: "/tmp/ollama",
			wantErr:   true,
		},
		{
			name:      "runner denied on proc read error",
			subcmd:    "runner",
			selfExe:   selfBinary,
			parentErr: errors.New("eacces"),
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			withMockProcExes(
				t,
				func() (string, error) { return tc.selfExe, tc.selfErr },
				func() (string, error) { return tc.parentExe, tc.parentErr },
			)
			err := checkHarmonyInternalSubcommand(tc.subcmd)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tc.subcmd) || !strings.Contains(err.Error(), "open the Ollama app") {
					t.Fatalf("unexpected error: %q", err.Error())
				}
			} else if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestHandleHarmonyDirectServe(t *testing.T) {
	const (
		hnpDir     = "/data/service/hnp/ollama.org/ollama_1.0/bin"
		selfBinary = hnpDir + "/ollama"
		appBinary  = hnpDir + "/ollama-app"
	)

	origHB, origLaunch := harmonyHeartbeat, harmonyLaunchApp
	t.Cleanup(func() {
		harmonyHeartbeat = origHB
		harmonyLaunchApp = origLaunch
	})

	t.Run("managed serve proceeds normally", func(t *testing.T) {
		t.Setenv(harmonyManagedServeEnv, "1")
		withMockProcExes(t,
			func() (string, error) { return selfBinary, nil },
			func() (string, error) { return appBinary, nil },
		)
		handled, err := handleHarmonyDirectServe(context.Background())
		if err != nil || handled {
			t.Fatalf("expected (false, nil), got (%v, %v)", handled, err)
		}
	})

	t.Run("direct serve reports already running when app heartbeat succeeds", func(t *testing.T) {
		t.Setenv(harmonyManagedServeEnv, "")
		withMockProcExes(t,
			func() (string, error) { return selfBinary, nil },
			func() (string, error) { return "/system/bin/sh", nil },
		)
		launchCalled := false
		harmonyHeartbeat = func(context.Context) error { return nil }
		harmonyLaunchApp = func(context.Context) error { launchCalled = true; return nil }
		handled, err := handleHarmonyDirectServe(context.Background())
		if err != nil || !handled {
			t.Fatalf("expected (true, nil), got (%v, %v)", handled, err)
		}
		if launchCalled {
			t.Fatal("should not launch app when already running")
		}
	})

	t.Run("direct serve auto-launches app when permitted", func(t *testing.T) {
		t.Setenv(harmonyManagedServeEnv, "")
		withMockProcExes(t,
			func() (string, error) { return selfBinary, nil },
			func() (string, error) { return "/system/bin/sh", nil },
		)
		checks := 0
		harmonyHeartbeat = func(context.Context) error {
			checks++
			if checks == 1 {
				return errors.New("connection refused")
			}
			return nil
		}
		harmonyLaunchApp = func(context.Context) error { return nil }
		handled, err := handleHarmonyDirectServe(context.Background())
		if err != nil || !handled {
			t.Fatalf("expected (true, nil), got (%v, %v)", handled, err)
		}
	})

	t.Run("direct serve guides user when auto-launch is unavailable", func(t *testing.T) {
		t.Setenv(harmonyManagedServeEnv, "")
		withMockProcExes(t,
			func() (string, error) { return selfBinary, nil },
			func() (string, error) { return "/system/bin/sh", nil },
		)
		harmonyHeartbeat = func(context.Context) error { return errors.New("connection refused") }
		harmonyLaunchApp = func(context.Context) error { return errors.New("permission denied") }
		handled, err := handleHarmonyDirectServe(context.Background())
		if !handled || err == nil || !strings.Contains(err.Error(), "open the Ollama app") {
			t.Fatalf("expected guidance error, got (%v, %v)", handled, err)
		}
	})
}

func TestStartAppHarmonyGuidance(t *testing.T) {
	origLaunch := harmonyLaunchApp
	t.Cleanup(func() { harmonyLaunchApp = origLaunch })
	harmonyLaunchApp = func(context.Context) error { return errors.New("permission denied") }

	err := startApp(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error when server is not running")
	}
	if strings.Contains(err.Error(), "run 'ollama serve'") {
		t.Fatalf("HarmonyOS startApp error must not suggest running ollama serve: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "open the Ollama app") {
		t.Fatalf("expected HarmonyOS guidance to open Ollama app, got: %q", err.Error())
	}
}
