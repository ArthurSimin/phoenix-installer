//go:build !linux && !windows && !darwin

package install

import (
	"context"
	"fmt"
	"runtime"
)

func installPlatform(context.Context, Options) (Result, error) {
	return Result{}, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
}
