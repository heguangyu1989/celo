package gitlab

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/heguangyu1989/celo/pkg/config"
)

type Client struct {
	baseURL string
	token   string
	http    *resty.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    resty.New(),
	}
}

func NewClientFromConfig() (*Client, error) {
	gitInfo, err := GetGitInfo()
	if err != nil {
		return nil, err
	}
	if config.C.GitlabToken == "" {
		return nil, fmt.Errorf("gitlab_token must be set in config")
	}
	baseURL := fmt.Sprintf("%s://%s/api/v4", gitInfo.GitPathInfo.Scheme, gitInfo.GitPathInfo.Host)
	return NewClient(baseURL, config.C.GitlabToken), nil
}

func ProjectIDFromGit() (string, error) {
	gitInfo, err := GetGitInfo()
	if err != nil {
		return "", err
	}
	return gitInfo.GitPathInfo.Path2GitLabID()
}

func (c *Client) newRequest() *resty.Request {
	return c.http.R().SetHeader("PRIVATE-TOKEN", c.token)
}
