package parser //nolint:testpackage

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePlatform(t *testing.T) {
	t.Run("not_found_unknown_host", func(t *testing.T) {
		// Arrange
		host := "entreprise.onpremise.gitsome.org"

		// Act
		platform, ok := parsePlatform(host)

		// Assert
		assert.False(t, ok)
		assert.Empty(t, platform)
	})

	t.Run("found", func(t *testing.T) {
		type testcase struct {
			Expected string
			Host     string
		}
		cases := []testcase{
			{Host: "bitbucket.org", Expected: Bitbucket},
			{Host: "stash.example.com", Expected: Bitbucket},
			{Host: "gitea.org", Expected: Gitea},
			{Host: "github.com", Expected: GitHub},
			{Host: "gitlab.com", Expected: GitLab},
		}
		for _, tc := range cases {
			t.Run(tc.Host, func(t *testing.T) {
				// Act
				platform, ok := parsePlatform(tc.Host)

				// Assert
				assert.True(t, ok)
				assert.Equal(t, tc.Expected, platform)
			})
		}
	})
}
