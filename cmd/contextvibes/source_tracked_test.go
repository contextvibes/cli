package main_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNoIgnoredGoSource fails when a Go file under cmd/ or internal/ is hidden by .gitignore.
// Such a file builds locally but is missing from every clone and from `go install` (issue #88).
func TestNoIgnoredGoSource(t *testing.T) {
	t.Parallel()

	const root = "../.."

	_, err := os.Stat(root + "/.git")
	if err != nil {
		t.Skip("not a git checkout")
	}

	// Go caches test results and cannot see what git reads. Reading the ignore rules and
	// the source folders here makes a change to either of them run the test again.
	_, err = os.ReadFile(root + "/.gitignore")
	require.NoError(t, err)

	for _, dir := range []string{"/cmd", "/internal"} {
		err = filepath.WalkDir(root+dir, func(_ string, _ fs.DirEntry, err error) error { return err })
		require.NoError(t, err)
	}

	out, err := exec.CommandContext(
		t.Context(), "git", "-C", root, "ls-files",
		"--others", "--ignored", "--exclude-standard", "--", "cmd/*.go", "internal/*.go",
	).CombinedOutput()
	require.NoError(t, err, string(out))

	require.Empty(t, strings.TrimSpace(string(out)), "Go files hidden by .gitignore")
}
