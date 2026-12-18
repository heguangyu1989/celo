package gitlab

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/heguangyu1989/celo/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateMergeRequestRejectsEmptyTokenBeforeRequest(t *testing.T) {
	old := config.C
	defer func() { config.C = old }()
	config.C = config.Config{}
	prependFakeGit(t, `#!/bin/sh
echo 'remote.origin.url=git@gitlab.example.com:group/project.git'
`)

	_, err := NewClientFromConfig()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "gitlab_token")
}

func TestCreateMergeRequestReturnsGitInfoError(t *testing.T) {
	prependFakeGit(t, `#!/bin/sh
exit 1
`)

	_, err := NewClientFromConfig()

	require.Error(t, err)
}

func TestHTTPStatusError(t *testing.T) {
	resp := &resty.Response{
		Request:     &resty.Request{URL: "https://gitlab.example.com/api"},
		RawResponse: &http.Response{StatusCode: http.StatusInternalServerError},
	}
	err := getHTTPStatusErr(resp)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "http code")
}

func TestClientCreateMergeRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v4/projects/group%2Fproject/merge_requests", r.URL.EscapedPath())
		assert.Equal(t, "token", r.Header.Get("PRIVATE-TOKEN"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"iid": 12, "source_branch": "feature", "target_branch": "main", "title": "Add feature", "web_url": "https://gitlab.example.com/mr/12"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	err := c.CreateMergeRequest("group%2Fproject", "feature", "main", "Add feature", []string{"label1"})
	require.NoError(t, err)
}

func TestClientCreateMergeRequestHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, "bad request")
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	err := c.CreateMergeRequest("group%2Fproject", "feature", "main", "Add feature", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}
