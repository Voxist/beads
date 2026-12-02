package dolt

import (
	"errors"
	"strings"
	"testing"

	"github.com/steveyegge/beads/internal/storage"
)

// TestGlobalIdentityMismatchKeepsBothContracts pins verifyGlobalProjectIdentity's
// refusal as this fork builds it: upstream's globalProjectIdentityMismatchError
// text, unchanged, with storage.ErrStoreIdentityMismatch attached through
// withIdentityMismatchSentinel. Until the 2026-12-02 resync the fork built this
// refusal with its own newProjectIdentityMismatchError; upstream's builder
// replaced it because it prints each ID on its own labeled line.
func TestGlobalIdentityMismatchKeepsBothContracts(t *testing.T) {
	inner := globalProjectIdentityMismatchError("global-uuid-ccc", "db-uuid-ddd")
	err := withIdentityMismatchSentinel(inner)

	if !errors.Is(err, storage.ErrStoreIdentityMismatch) {
		t.Errorf("error does not wrap storage.ErrStoreIdentityMismatch: %v", err)
	}
	if got, want := err.Error(), inner.Error(); got != want {
		t.Errorf("wrapper altered the operator-facing message\ngot:\n%s\nwant:\n%s", got, want)
	}
	for _, want := range []string{"GLOBAL PROJECT IDENTITY MISMATCH — refusing to connect", "global-uuid-ccc", "db-uuid-ddd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error message missing %q: %v", want, err)
		}
	}
}

// TestWithIdentityMismatchSentinelKeepsBothContracts pins the wrapper that
// verifyProjectIdentity now goes through.
//
// TestGlobalIdentityMismatchKeepsBothContracts covers the global refusal; this
// test covers the per-project one, which verifyProjectIdentity builds. The
// wrapper exists precisely because the two contracts conflict — upstream's test
// asserts an exact header string, so the sentinel cannot be interpolated into
// the message — so both halves are asserted here together.
func TestWithIdentityMismatchSentinelKeepsBothContracts(t *testing.T) {
	inner := projectIdentityMismatchError("local-id", "db-id", "mydb", false)
	wrapped := withIdentityMismatchSentinel(inner)

	if !errors.Is(wrapped, storage.ErrStoreIdentityMismatch) {
		t.Errorf("wrapped error does not satisfy errors.Is(_, ErrStoreIdentityMismatch): %v", wrapped)
	}
	if got, want := wrapped.Error(), inner.Error(); got != want {
		t.Errorf("wrapper altered the operator-facing message\ngot:\n%s\nwant:\n%s", got, want)
	}
	// Upstream's exact wording must survive the wrap, byte for byte.
	if !strings.Contains(wrapped.Error(), "PROJECT IDENTITY MISMATCH — refusing to connect") {
		t.Errorf("upstream's header string was lost through the wrapper:\n%s", wrapped.Error())
	}
	if withIdentityMismatchSentinel(nil) != nil {
		t.Error("withIdentityMismatchSentinel(nil) must stay nil")
	}
}
