package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// doc:begin

// apiRequest is one call to the API.
type apiRequest struct {
	method string
	path   string
	query  url.Values
	body   any
}

// call sends r, decodes the response into out (nil discards it), and wraps
// any error once with op, such as "create denylist".
func (c *Client) call(ctx context.Context, op string, r apiRequest, out any) error {
	req, err := c.newRequest(ctx, r.method, r.path, r.query, r.body)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := c.do(ctx, req, out); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// Create adds request.Denylist to the profile's denylist.
func (s *DenylistService) Create(ctx context.Context, request *CreateDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("create denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	return s.client.call(ctx, "create denylist", apiRequest{method: http.MethodPut, path: path, body: request.Denylist}, nil)
}

// doc:end
