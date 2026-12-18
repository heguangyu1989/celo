package gitlab

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientListMRDiscussions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v4/projects/group%2Fproject/merge_requests/11/discussions", r.URL.EscapedPath())
		assert.Equal(t, "token", r.Header.Get("PRIVATE-TOKEN"))
		assert.Equal(t, "100", r.URL.Query().Get("per_page"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[
			{
				"id": "d1",
				"individual_note": false,
				"notes": [{
					"id": 1,
					"type": "DiffNote",
					"body": "hello",
					"author": {"username": "reviewer-bot"},
					"resolvable": true,
					"resolved": false,
					"position": {"new_path": "a.go", "new_line": 10}
				}]
			},
			{
				"id": "d2",
				"individual_note": true,
				"notes": [{
					"id": 2,
					"body": "top",
					"author": {"username": "alice"},
					"resolvable": false,
					"resolved": false
				}]
			}
		]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	out, err := c.ListMRDiscussions("group%2Fproject", 11, 100)
	require.NoError(t, err)
	require.Len(t, out, 2)
	assert.Equal(t, "reviewer-bot", out[0].AuthorUsername())
	assert.Equal(t, "a.go", out[0].Notes[0].Position.NewPath)
	assert.True(t, out[0].IsResolvable())
	assert.False(t, out[0].IsResolved())
}

func TestClientReplyToDiscussion(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v4/projects/group%2Fproject/merge_requests/11/discussions/d1/notes", r.URL.EscapedPath())
		assert.Equal(t, "token", r.Header.Get("PRIVATE-TOKEN"))
		_ = r.ParseForm()
		gotBody = r.Form.Get("body")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id": 10}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	err := c.ReplyToDiscussion("group%2Fproject", 11, "d1", "reply body")
	require.NoError(t, err)
	assert.Equal(t, "reply body", gotBody)
}

func TestClientResolveDiscussion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/api/v4/projects/group%2Fproject/merge_requests/11/discussions/d1", r.URL.EscapedPath())
		assert.Equal(t, "true", r.URL.Query().Get("resolved"))
		assert.Equal(t, "token", r.Header.Get("PRIVATE-TOKEN"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	err := c.ResolveDiscussion("group%2Fproject", 11, "d1", true)
	require.NoError(t, err)
}

func TestClientCreateMRNote(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v4/projects/group%2Fproject/merge_requests/11/notes", r.URL.EscapedPath())
		_ = r.ParseForm()
		gotBody = r.Form.Get("body")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id": 11}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "token")
	err := c.CreateMRNote("group%2Fproject", 11, "top note")
	require.NoError(t, err)
	assert.Equal(t, "top note", gotBody)
}

func TestFilterDiscussions(t *testing.T) {
	discussions := []Discussion{
		{ID: "1", Notes: []Note{{Author: Author{Username: "reviewer-bot"}, Resolved: false, Resolvable: true}}},
		{ID: "2", Notes: []Note{{Author: Author{Username: "reviewer-bot"}, Resolved: true, Resolvable: true}}},
		{ID: "3", Notes: []Note{{Author: Author{Username: "alice"}, Resolved: false, Resolvable: true}}},
	}

	out := FilterDiscussions(discussions, ReviewFilter{Author: "reviewer-bot", OpenOnly: true})
	require.Len(t, out, 1)
	assert.Equal(t, "1", out[0].ID)

	out = FilterDiscussions(discussions, ReviewFilter{})
	assert.Len(t, out, 3)
}

func TestClientListMRDiscussionsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"401 Unauthorized"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/api/v4", "bad")
	_, err := c.ListMRDiscussions("group%2Fproject", 11, 100)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestReviewFilterJSONRoundTrip(t *testing.T) {
	// Smoke test JSON serialization used by CLI output.
	d := Discussion{
		ID: "x",
		Notes: []Note{{
			ID:     1,
			Body:   "b",
			Author: Author{Username: "u"},
			Position: &Position{
				NewPath: "p",
				NewLine: intPtr(3),
			},
		}},
	}
	b, err := json.Marshal(d)
	require.NoError(t, err)
	assert.True(t, strings.Contains(string(b), `"new_line":3`))
}

func intPtr(v int) *int { return &v }
