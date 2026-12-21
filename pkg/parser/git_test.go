package parser //nolint:testpackage

import (
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGit(t *testing.T) {
	t.Run("error_no_git", func(t *testing.T) {
		// Act
		_, err := Git(t.TempDir())

		// Assert
		assert.ErrorContains(t, err, "open repository")
	})

	t.Run("error_invalid_remote_hides_credentials", func(t *testing.T) {
		// Arrange
		destdir := t.TempDir()
		repository, err := git.PlainInit(destdir, false)
		require.NoError(t, err)
		_, err = repository.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{"https://oauth2:secret%zz@gitlab.com/kickr-dev/engine"}})
		require.NoError(t, err)

		// Act
		_, err = Git(destdir)

		// Assert
		require.ErrorContains(t, err, "invalid git remote URL")
		assert.NotContains(t, err.Error(), "secret")
	})

	t.Run("success", func(t *testing.T) {
		// Arrange
		destdir := t.TempDir()
		repository, err := git.PlainInit(destdir, false)
		require.NoError(t, err)
		_, err = repository.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{"git@gitlab.com:kickr-dev/engine.git"}})
		require.NoError(t, err)
		expected := VCS{
			ProjectHost: "gitlab.com",
			ProjectName: "engine",
			ProjectPath: "kickr-dev/engine",
			Platform:    GitLab,
		}

		// Act
		vcs, err := Git(destdir)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, expected, vcs)
	})
}

func TestGitOriginURL(t *testing.T) {
	t.Run("error_no_remote", func(t *testing.T) {
		// Arrange
		repository, err := git.Init(memory.NewStorage(), memfs.New())
		require.NoError(t, err)

		// Act
		_, err = gitOriginURL(repository)

		// Assert
		assert.ErrorContains(t, err, "get remote 'origin'")
	})

	t.Run("success_valid_git_repository", func(t *testing.T) {
		// Arrange
		repository, err := git.Init(memory.NewStorage(), memfs.New())
		require.NoError(t, err)
		_, err = repository.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{"https://gitlab.com/kickr-dev/engine"}})
		require.NoError(t, err)

		// Act
		originURL, err := gitOriginURL(repository)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "https://gitlab.com/kickr-dev/engine", originURL)
	})
}

func TestGitTags(t *testing.T) {
	t.Run("success_no_tags", func(t *testing.T) {
		// Arrange
		repository, err := git.Init(memory.NewStorage(), memfs.New())
		require.NoError(t, err)

		// Act
		tags, err := gitTags(repository)

		// Assert
		require.NoError(t, err)
		assert.Empty(t, tags)
	})

	t.Run("success_has_tags", func(t *testing.T) {
		// Arrange
		repository, err := git.Init(memory.NewStorage(), memfs.New())
		require.NoError(t, err)
		worktree, err := repository.Worktree()
		require.NoError(t, err)
		hash, err := worktree.Commit("message", &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{}})
		require.NoError(t, err)
		_, err = repository.CreateTag("v0.1.0", hash, &git.CreateTagOptions{
			Message: "message",
			Tagger:  &object.Signature{},
		})
		require.NoError(t, err)
		_, err = repository.CreateTag("v1.0.0", hash, &git.CreateTagOptions{
			Message: "message",
			Tagger:  &object.Signature{},
		})
		require.NoError(t, err)

		// Act
		tags, err := gitTags(repository)

		// Assert
		require.NoError(t, err)
		assert.Len(t, tags, 2)
		for _, tag := range []string{"v0.1.0", "v1.0.0"} {
			assert.Contains(t, tags, tag)
		}
	})
}

func TestGitParseRemote(t *testing.T) {
	t.Run("empty_remote", func(t *testing.T) {
		// Act
		host, subpath := gitParseRemote("")

		// Assert
		assert.Empty(t, host)
		assert.Empty(t, subpath)
	})

	t.Run("no_port", func(t *testing.T) {
		// Arrange
		remotes := []string{
			"git@gitlab.com:kickr-dev/engine.git",
			"http://gitlab.com/kickr-dev/engine.git",
			"http://x-access-token:ghp_xxx@gitlab.com/kickr-dev/engine.git",
			"https://gitlab.com/kickr-dev/engine.git",
			"https://x-access-token:ghp_xxx@gitlab.com/kickr-dev/engine.git",
			"ssh://git@gitlab.com/kickr-dev/engine.git",
		}
		for _, remote := range remotes {
			t.Run(remote, func(t *testing.T) {
				// Act
				host, subpath := gitParseRemote(remote)

				// Assert
				assert.Equal(t, "gitlab.com", host)
				assert.Equal(t, "kickr-dev/engine", subpath)
			})
		}
	})

	t.Run("path_less_remote", func(t *testing.T) {
		// Act
		host, subpath := gitParseRemote("https://github.com")

		// Assert
		assert.Equal(t, "github.com", host)
		assert.Empty(t, subpath)
	})

	t.Run("port", func(t *testing.T) {
		// Arrange
		remotes := []string{
			"git@github.com:22/kickr-dev/engine.git",
			"http://github.com:22/kickr-dev/engine.git",
			"http://x-access-token:ghp_xxx@github.com:22/kickr-dev/engine.git",
			"https://github.com:22/kickr-dev/engine.git",
			"https://x-access-token:ghp_xxx@github.com:22/kickr-dev/engine.git",
			"ssh://git@github.com:22/kickr-dev/engine.git",
		}
		for _, remote := range remotes {
			t.Run(remote, func(t *testing.T) {
				// Act
				host, subpath := gitParseRemote(remote)

				// Assert
				assert.Equal(t, "github.com:22", host)
				assert.Equal(t, "kickr-dev/engine", subpath)
			})
		}
	})
}
