package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/kickr-dev/engine/pkg/files"
	"gitlab.com/kickr-dev/engine/pkg/parser"
)

func TestHugoComposeModule(t *testing.T) {
	expected := parser.HugoModule{HugoVersion: parser.HugoVersion{Max: "0.160.0", Min: "0.150.0"}}

	t.Run("success_config", func(t *testing.T) {
		// Arrange
		compose := parser.HugoCompose{HugoConfig: &parser.HugoConfig{Module: expected}}

		// Act
		module := compose.Module()

		// Assert
		assert.Equal(t, expected, module)
	})

	t.Run("success_theme", func(t *testing.T) {
		// Arrange
		compose := parser.HugoCompose{HugoTheme: &parser.HugoTheme{Module: expected}}

		// Act
		module := compose.Module()

		// Assert
		assert.Equal(t, expected, module)
	})

	t.Run("success_empty", func(t *testing.T) {
		// Act
		module := parser.HugoCompose{}.Module()

		// Assert
		assert.Equal(t, parser.HugoModule{}, module)
	})
}

func TestHugo(t *testing.T) {
	t.Run("error_no_hugo", func(t *testing.T) {
		// Arrange
		destdir := t.TempDir()

		// Act
		_, err := parser.ReadHugo(destdir)

		// Assert
		assert.ErrorIs(t, err, parser.ErrNoHugo)
	})

	t.Run("success_detected_hugo", func(t *testing.T) {
		// Arrange
		destdir := t.TempDir()

		err := os.WriteFile(filepath.Join(destdir, "hugo.toml"), []byte("title = 'Hugo Title'\nname = 'Should not be there'"), files.RwRR)
		require.NoError(t, err)

		expected := parser.HugoCompose{HugoConfig: &parser.HugoConfig{Title: "Hugo Title"}}

		// Act
		config, err := parser.ReadHugo(destdir)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, config)
	})

	t.Run("success_detected_hugo_theme", func(t *testing.T) {
		// Arrange
		destdir := t.TempDir()

		err := os.WriteFile(filepath.Join(destdir, "theme.toml"), []byte("name = 'Theme Title'\ntitle = 'Should not be there'"), files.RwRR)
		require.NoError(t, err)

		expected := parser.HugoCompose{HugoTheme: &parser.HugoTheme{Name: "Theme Title"}}

		// Act
		config, err := parser.ReadHugo(destdir)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, config)
	})
}
