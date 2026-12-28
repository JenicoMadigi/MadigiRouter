//go:build !windows

package client

import (
	"context"
	"fmt"
)

// PlatformRun only supports manual installation outside Windows, where the
// documented installationMethod values target Windows installers.
func PlatformRun(ctx context.Context, plan InstallPlan, logPath string) (int, error) {
	if plan.Manual {
		return -1, ErrManualInstall
	}
	return -1, &OpError{Code: "unsupported", Detail: fmt.Sprintf("installationMethod %q is only supported on Windows", plan.Method)}
}
