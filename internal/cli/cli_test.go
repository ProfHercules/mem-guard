package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ProfHercules/mem-guard/internal/cli"
)

// chdirToRepoRoot moves the test working directory to the repo root so that
// "./testdata/..." resolves the same way it does for the root package.
func chdirToRepoRoot(t *testing.T) {
	t.Helper()
	t.Chdir("../..")
}

func TestRun_Version(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"-version"}, &stdout, &stderr)
	assert.Equal(t, 0, code)
	assert.Contains(t, stdout.String(), "mem-guard")
	assert.Contains(t, stdout.String(), "commit")
}

func TestRun_HelpReturnsZero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"-h"}, &stdout, &stderr)
	assert.Equal(t, 0, code)
	assert.Contains(t, stderr.String(), "Usage:")
}

func TestRun_UnknownFlagReturnsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"-this-flag-does-not-exist"}, &stdout, &stderr)
	assert.Equal(t, 2, code)
}

func TestRun_BoundedTestdataExitsZero(t *testing.T) {
	chdirToRepoRoot(t)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"./testdata/bounded"}, &stdout, &stderr)
	assert.Equal(t, 0, code, "stderr=%q stdout=%q", stderr.String(), stdout.String())
}

func TestRun_UnboundedTestdataExitsOne(t *testing.T) {
	chdirToRepoRoot(t)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"./testdata/unbounded"}, &stdout, &stderr)
	assert.Equal(t, 1, code, "expected error-severity findings to cause exit 1")
	assert.NotEmpty(t, stdout.String(), "expected findings on stdout")
}

func TestRun_NoExitCodeOverridesExitOne(t *testing.T) {
	chdirToRepoRoot(t)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"-no-exit-code", "./testdata/unbounded"}, &stdout, &stderr)
	assert.Equal(t, 0, code)
	assert.NotEmpty(t, stdout.String())
}

func TestRun_JSONOutputIsValid(t *testing.T) {
	chdirToRepoRoot(t)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"-json", "-no-exit-code", "./testdata/unbounded"}, &stdout, &stderr)
	require.Equal(t, 0, code)

	out := strings.TrimSpace(stdout.String())
	require.NotEmpty(t, out, "expected JSON output")

	var parsed []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &parsed), "JSON output must parse")
	assert.NotEmpty(t, parsed, "expected at least one finding")
}

func TestRun_BadPackagePatternExitsTwo(t *testing.T) {
	chdirToRepoRoot(t)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"./does/not/exist"}, &stdout, &stderr)
	assert.Equal(t, 2, code)
	assert.Contains(t, stderr.String(), "mem-guard:")
}
