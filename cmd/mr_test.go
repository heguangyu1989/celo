package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/heguangyu1989/celo/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMRCommandsValidation(t *testing.T) {
	assert.Error(t, runMRCommentsCmd(getMRCommentsCmd(), []string{"abc"}))
	assert.Error(t, runMRReplyCmd(getMRReplyCmd(), []string{"11", "d1"}))
	assert.Error(t, runMRCommentCmd(getMRCommentCmd(), []string{"11"}))
}

func TestMRCommentsAndActionsWithFakeServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v4/projects/group/project/merge_requests/11/discussions":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"id":"d1","individual_note":false,"notes":[{"id":1,"body":"hi","author":{"username":"reviewer-bot"},"resolvable":true,"resolved":false}]}]`))
		case "/api/v4/projects/group/project/merge_requests/11/discussions/d1/notes":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":2}`))
		case "/api/v4/projects/group/project/merge_requests/11/discussions/d1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		case "/api/v4/projects/group/project/merge_requests/11/notes":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":3}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	remoteURL := fmt.Sprintf("http://%s/group/project.git", u.Host)

	old := config.C
	defer func() { config.C = old }()
	config.C = config.Config{GitlabToken: "token"}

	prependFakeGitCmd(t, fmt.Sprintf(`#!/bin/sh
echo 'remote.origin.url=%s'
`, remoteURL))

	require.NoError(t, runMRCommentsCmd(getMRCommentsCmd(), []string{"11"}))
	require.NoError(t, runMRReplyCmd(getMRReplyCmd(), []string{"11", "d1", "reply"}))
	require.NoError(t, runMRCommentCmd(getMRCommentCmd(), []string{"11", "note"}))

	resolveCmd := getMRResolveCmd(true)
	require.NoError(t, resolveCmd.RunE(resolveCmd, []string{"11", "d1"}))
}
