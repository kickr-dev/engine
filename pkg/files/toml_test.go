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

func TestReadTOML(t *testing.T) {
	t.Run("error_not_found", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{}

		// Act
		var actual testconfig
		err := files.ReadTOML(fsys, "file.toml", &actual)

		// Assert
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("error_unmarshal", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.toml": {Data: []byte(`key == 'some value'`)}}

		// Act
		var actual testconfig
		err := files.ReadTOML(fsys, "file.toml", &actual)

		// Assert
		assert.ErrorContains(t, err, "unmarshal")
	})

	t.Run("success", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.toml": {Data: []byte("slice = [ 'value' ]\nstring = 'value'")}}
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		var actual testconfig
		err := files.ReadTOML(fsys, "file.toml", &actual)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}

func TestReadTOMLFunc(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Arrange
		fsys := fstest.MapFS{"file.toml": {Data: []byte("slice = [ 'value' ]\nstring = 'value'")}}
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		var actual testconfig
		err := files.ReadTOMLFunc(fsys, "file.toml")(&actual)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}

func TestWriteTOML(t *testing.T) {
	t.Run("error_open_file", func(t *testing.T) {
		// Arrange
		src := filepath.Join(t.TempDir(), "file.toml")
		require.NoError(t, os.Mkdir(src, files.RwxRxRxRx))

		// Act
		err := files.WriteTOML(src, testconfig{})

		// Assert
		assert.ErrorContains(t, err, "write file")
	})

	t.Run("success", func(t *testing.T) {
		// Arrange
		src := filepath.Join(t.TempDir(), "dir", "file.toml")
		expected := testconfig{
			Slice:  []string{"value"},
			String: "value",
		}

		// Act
		require.NoError(t, files.WriteTOML(src, expected))

		// Assert
		var actual testconfig
		err := files.ReadTOML(os.DirFS(filepath.Dir(src)), filepath.Base(src), &actual)
		require.NoError(t, err)
		assert.Equal(t, expected, actual)
	})
}
