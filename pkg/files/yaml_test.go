package files_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/kickr-dev/engine/pkg/files"
)

type testconfig struct {
	Slice  []string `json:"slice,omitempty"  yaml:"slice,omitempty"  toml:"slice,omitempty"`
	String string   `json:"string,omitempty" yaml:"string,omitempty" toml:"string,omitempty"`
}

func TestReadYAML(t *testing.T) {
	t.Run("error_not_found", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{}

		// Act
		var actual testconfig
		err := files.ReadYAML(fsys, "file.yaml", &actual)

		// Assert
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("error_unmarshal", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.yaml": {Data: []byte(`{ "string":>> "value" }`)}}

		// Act
		var actual testconfig
		err := files.ReadYAML(fsys, "file.yaml", &actual)

		// Assert
		assert.ErrorContains(t, err, "unmarshal")
		assert.Zero(t, actual)
	})

	t.Run("success", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.yaml": {Data: []byte("slice:\n  - value\nstring: value\n")}}
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		var actual testconfig
		err := files.ReadYAML(fsys, "file.yaml", &actual)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}

func TestReadYAMLFunc(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.yaml": {Data: []byte("slice:\n  - value\nstring: value\n")}}
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		var actual testconfig
		err := files.ReadYAMLFunc(fsys, "file.yaml")(&actual)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}

func TestWriteYAML(t *testing.T) {
	t.Run("error_open_file", func(t *testing.T) {
		// Arrange
		src := filepath.Join(t.TempDir(), "file.yaml")
		require.NoError(t, os.Mkdir(src, files.RwxRxRxRx))

		// Act
		err := files.WriteYAML(src, testconfig{})

		// Assert
		assert.ErrorContains(t, err, "write file")
	})

	t.Run("success", func(t *testing.T) {
		// Arrange
		src := filepath.Join(t.TempDir(), "dir", "file.yaml")
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		require.NoError(t, files.WriteYAML(src, expected))

		// Assert
		var actual testconfig
		err := files.ReadYAML(os.DirFS(filepath.Dir(src)), filepath.Base(src), &actual)
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}
