package generator

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	// FileGitignore is the filename representation for .gitignore.
	FileGitignore = ".gitignore"
	// GitignoreBaseURL is the Toptal base URL to retrieve .gitignore templates.
	GitignoreBaseURL = "https://www.toptal.com/developers/gitignore/api"
)

// ErrNoTemplates is returned when templates slice input in FetchGitignore function is empty.
var ErrNoTemplates = errors.New("no templates provided")

// FetchGitignore fetches a combined .gitignore using the [Gitignore API]
// and returns the obtained result without writing it anywhere.
//
//	type Config struct { ... }
//
//	func GeneratorGitignore(ctx context.Context, root *os.Root, config Config) error {
//		content, err := generator.FetchGitignore(ctx, cleanhttp.DefaultClient(), "java", "linux")
//		// handle err
//		...
//	}
//
// Note: the full list of templates is available on [Gitignore listing].
//
// [Gitignore API]: https://docs.gitignore.io/use/api
// [Gitignore listing]: https://www.toptal.com/developers/gitignore/api/list
func FetchGitignore(ctx context.Context, httpClient *http.Client, templates ...string) ([]byte, error) {
	if httpClient == nil {
		return nil, ErrNoClient
	}
	if len(templates) == 0 {
		return nil, ErrNoTemplates
	}

	endpoint, err := url.JoinPath(GitignoreBaseURL, url.PathEscape(strings.Join(templates, ",")))
	if err != nil {
		return nil, fmt.Errorf("build gitignore url: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	response, err := httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("get '%s': %w", endpoint, err)
	}
	defer response.Body.Close()
	return readBody(response, endpoint)
}
