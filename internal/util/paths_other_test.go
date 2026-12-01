//go:build !windows

package util_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ngbcoder/Unseal/internal/util"
)

func TestAsUncIfLongReturnsAbsOnNonWindows(t *testing.T) {
	rel := filepath.Join("sub", "file.m4b")
	got := util.AsUncIfLong(rel)
	if !filepath.IsAbs(got) {
		t.Errorf("AsUncIfLong(%q) = %q, want an absolute path", rel, got)
	}
	if strings.HasPrefix(got, `\\?\`) {
		t.Errorf("AsUncIfLong(%q) = %q, must not add Windows UNC prefix on non-Windows", rel, got)
	}
	if util.AsUncIfLong("") != "" {
		t.Errorf("AsUncIfLong(\"\") = %q, want empty string", util.AsUncIfLong(""))
	}
}
