package gitlab

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/heguangyu1989/celo/pkg/p"
)

func (c *Client) CreateMergeRequest(projectID, srcBranch, targetBranch, title string, tags []string) error {
	data := map[string]string{
		"id":            projectID,
		"source_branch": srcBranch,
		"target_branch": targetBranch,
		"title":         title,
		"description":   "",
		"labels":        strings.Join(tags, ","),
	}

	reqURL := fmt.Sprintf("%s/projects/%s/merge_requests", c.baseURL, projectID)
	p.Info(fmt.Sprintf("gitlabCreateMR request : %s", reqURL))
	createResp := GitLabMergeRequest{}
	resp, err := c.newRequest().
		SetResult(&createResp).
		SetBody(data).
		Post(reqURL)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusCreated {
		return getHTTPStatusErr(resp)
	}
	p.Info(fmt.Sprintf("url : %s", createResp.GetMergeRequestSlim().Url))
	return nil
}

func getHTTPStatusErr(resp *resty.Response) error {
	return fmt.Errorf("request %s failed: http code %d, body: %s", resp.Request.URL, resp.StatusCode(), resp.String())
}
