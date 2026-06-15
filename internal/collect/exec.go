package collect

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

func runReadOnly(name string, args ...string) (string, bool) {
	if _, err := exec.LookPath(name); err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(out)), false
	}
	return strings.TrimSpace(string(out)), true
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func unsupportedWarning(err error) string {
	if err == nil || errors.Is(err, exec.ErrNotFound) {
		return ""
	}
	return err.Error()
}
