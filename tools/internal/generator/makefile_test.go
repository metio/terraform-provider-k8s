/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const repositoryRoot = "../../.."

// makeHarness runs the project's make targets in a scratch directory, with a go command that only records how it was called.
type makeHarness struct {
	projectDir string
	stubDir    string
}

func newMakeHarness(t *testing.T) *makeHarness {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}

	harness := &makeHarness{projectDir: t.TempDir(), stubDir: t.TempDir()}
	GenerateMakefiles("templates/makefile", harness.projectDir, nil)
	makefile, err := os.ReadFile(filepath.Join(repositoryRoot, "Makefile"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(harness.projectDir, "Makefile"), makefile, 0o600))

	// make runs the find commands of every prerequisite list while it parses project.mk
	for _, dir := range []string{
		"internal",
		"examples",
		"templates",
		"schemas/crd_v1",
		"schemas/openapi_v2",
		"tools/fetcher",
		"tools/internal/fetcher",
		"tools/generator",
		"tools/internal/generator/templates",
	} {
		require.NoError(t, os.MkdirAll(filepath.Join(harness.projectDir, dir), 0o750))
	}

	stub := "#!/bin/sh\necho \"$*\" >> \"$STUB_GO_LOG\"\nexit \"$STUB_GO_EXIT\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(harness.stubDir, "go"), []byte(stub), 0o700))
	return harness
}

// run calls make while the go stub exits with goExit, and returns the arguments of every go call along with make's error.
// The environment holds only what the recipes need, so neither a surrounding make nor the shell startup files of the user reach them.
func (h *makeHarness) run(t *testing.T, goExit int, args ...string) ([]string, error) {
	t.Helper()
	goLog := filepath.Join(t.TempDir(), "go.log")
	cmd := exec.Command("make", args...)
	cmd.Dir = h.projectDir
	cmd.Env = []string{
		"PATH=" + h.stubDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + h.projectDir,
		"ZDOTDIR=" + h.projectDir,
		"STUB_GO_LOG=" + goLog,
		"STUB_GO_EXIT=" + strconv.Itoa(goExit),
	}
	output, makeErr := cmd.CombinedOutput()
	t.Logf("make %s:\n%s", strings.Join(args, " "), output)

	logged, err := os.ReadFile(goLog)
	if os.IsNotExist(err) {
		return nil, makeErr
	}
	require.NoError(t, err)
	return strings.Split(strings.TrimSpace(string(logged)), "\n"), makeErr
}

func TestProjectMakefileMatchesTemplate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	GenerateMakefiles("templates/makefile", dir, nil)

	rendered, err := os.ReadFile(filepath.Join(dir, "project.mk"))
	require.NoError(t, err)
	committed, err := os.ReadFile(filepath.Join(repositoryRoot, "project.mk"))
	require.NoError(t, err)

	assert.Equal(t, string(rendered), string(committed))
}

func TestMakeFetchRunsFetcherEveryTime(t *testing.T) {
	t.Parallel()
	harness := newMakeHarness(t)

	for range 2 {
		calls, err := harness.run(t, 0, "fetch")
		require.NoError(t, err)
		assert.Equal(t, []string{"generate ./tools/fetch.go"}, calls)
	}
}

func TestMakeFetchFailsWithFetcher(t *testing.T) {
	t.Parallel()
	harness := newMakeHarness(t)

	calls, err := harness.run(t, 1, "fetch")

	require.Error(t, err)
	assert.Equal(t, []string{"generate ./tools/fetch.go"}, calls)
}

func TestMakeVetVetsEveryPackage(t *testing.T) {
	t.Parallel()
	harness := newMakeHarness(t)

	calls, err := harness.run(t, 0, "vet")

	require.NoError(t, err)
	assert.Equal(t, []string{"vet ./..."}, calls)
	assert.FileExists(t, filepath.Join(harness.projectDir, "out", "go-vet-sentinel"))
}

func TestMakeVetFailsWithGoVet(t *testing.T) {
	t.Parallel()
	harness := newMakeHarness(t)

	calls, err := harness.run(t, 1, "vet")

	require.Error(t, err)
	assert.Equal(t, []string{"vet ./..."}, calls)
	assert.NoFileExists(t, filepath.Join(harness.projectDir, "out", "go-vet-sentinel"))
}
