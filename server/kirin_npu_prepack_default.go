//go:build !harmonyos

package server

import (
	"context"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/manifest"
)

func prepareKirinNPUCacheForLayers(_ context.Context, _ []manifest.Layer, _ func(api.ProgressResponse)) {}

func prepareKirinNPUCacheForModelLayers(_ context.Context, _ []*modelLayer, _ func(api.ProgressResponse)) {}

func removeKirinNPUCacheForBlobs(_ ...string) {}

func pruneKirinNPUCache() {}
