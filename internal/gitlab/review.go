package gitlab

import (
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) ListMRDiscussions(projectID string, mrIID int, perPage int) ([]Discussion, error) {
	if perPage <= 0 {
		perPage = 100
	}
	u := fmt.Sprintf("%s/projects/%s/merge_requests/%d/discussions", c.baseURL, projectID, mrIID)
	var out []Discussion
	resp, err := c.newRequest().
		SetQueryParam("per_page", fmt.Sprintf("%d", perPage)).
		SetResult(&out).
		Get(u)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, getHTTPStatusErr(resp)
	}
	return out, nil
}

func (c *Client) ReplyToDiscussion(projectID string, mrIID int, discussionID, body string) error {
	u := fmt.Sprintf("%s/projects/%s/merge_requests/%d/discussions/%s/notes",
		c.baseURL, projectID, mrIID, url.PathEscape(discussionID))
	resp, err := c.newRequest().
		SetFormData(map[string]string{"body": body}).
		Post(u)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusCreated {
		return getHTTPStatusErr(resp)
	}
	return nil
}

func (c *Client) ResolveDiscussion(projectID string, mrIID int, discussionID string, resolved bool) error {
	u := fmt.Sprintf("%s/projects/%s/merge_requests/%d/discussions/%s",
		c.baseURL, projectID, mrIID, url.PathEscape(discussionID))
	resp, err := c.newRequest().
		SetQueryParam("resolved", fmt.Sprintf("%t", resolved)).
		Put(u)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusOK {
		return getHTTPStatusErr(resp)
	}
	return nil
}

func (c *Client) CreateMRNote(projectID string, mrIID int, body string) error {
	u := fmt.Sprintf("%s/projects/%s/merge_requests/%d/notes", c.baseURL, projectID, mrIID)
	resp, err := c.newRequest().
		SetFormData(map[string]string{"body": body}).
		Post(u)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusCreated {
		return getHTTPStatusErr(resp)
	}
	return nil
}

type ReviewFilter struct {
	Author   string
	OpenOnly bool
}

func FilterDiscussions(discussions []Discussion, filter ReviewFilter) []Discussion {
	out := make([]Discussion, 0, len(discussions))
	for _, d := range discussions {
		if filter.Author != "" && d.AuthorUsername() != filter.Author {
			continue
		}
		if filter.OpenOnly && (!d.IsResolvable() || d.IsResolved()) {
			continue
		}
		out = append(out, d)
	}
	return out
}
