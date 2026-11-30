package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// errNilRequest reports a nil request given to a method.
var errNilRequest = errors.New("request is nil")

// denylistAPIPath is the denylist's path below a profile.
const denylistAPIPath = "denylist"

// Client is the stubbed SDK client the helper hangs off.
type Client struct {
	httpClient *http.Client
	baseURL    *url.URL
}

// DenylistService is the stubbed service whose method uses the helper.
type DenylistService struct {
	client *Client
}

// CreateDenylistRequest is the stubbed input of DenylistService.Create.
type CreateDenylistRequest struct {
	ProfileID string
	Denylist  []string
}

// profileAPIPath returns the path of the profile with id.
func profileAPIPath(id string) string { return "/profiles/" + url.PathEscape(id) }

// newRequest builds a request for path below the base URL, with query and
// body encoded as JSON (nil sends none).
func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	u := c.baseURL.JoinPath(path)
	u.RawQuery = query.Encode()
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", err)
		}
		r = bytes.NewReader(data)
	}
	return http.NewRequestWithContext(ctx, method, u.String(), r)
}

// do sends req and decodes a JSON response into out, unless out is nil.
func (c *Client) do(_ context.Context, req *http.Request, out any) (err error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", req.Method, req.URL.Path, err)
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("%s %s: %s", req.Method, req.URL.Path, resp.Status)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
