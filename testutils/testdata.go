package testutils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"gitlab.com/kickr-dev/engine/pkg/files"
)

// tdv is a OnceValues to ensure testdata path is computed only once
// and avoid losing time during test to compute its path (since it's absolute, once computed it can be used by any test).
var tdv = sync.OnceValues(func() (string, error) {
	pwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get wd: %w", err)
	}

	for {
		mod := filepath.Join(pwd, "go.mod")
		if files.Exists(mod) {
			break
		}

		// handle root directory -> VolumeName (e.g. "C:") + os.PathSeparator
		if pwd == filepath.VolumeName(pwd)+string(os.PathSeparator) {
			return "", errors.New("no parent go.mod found")
		}
		pwd = filepath.Join(pwd, "..")
	}

	pwd, err = filepath.Abs(pwd)
	if err != nil {
		return "", fmt.Errorf("absolute path: %w", err)
	}
	return filepath.Join(pwd, "testdata"), nil
})

// Root opens dir as an os.Root, closed at the end of the test.
func Root(tb testing.TB, dir string) *os.Root {
	tb.Helper()

	root, err := os.OpenRoot(dir)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = root.Close() })
	return root
}

// Testdata returns the path to testdata folder based on current directory (determined with os.Getwd).
func Testdata(tb testing.TB) string {
	tb.Helper()

	testdata, err := tdv()
	if err != nil {
		tb.Fatal(err)
	}
	return testdata
}
