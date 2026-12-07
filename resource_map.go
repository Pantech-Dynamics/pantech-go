package pantech

import "context"

// ResourceMapService reads the resource map: everything the organization
// runs, what each resource has cost this month, and how the resources
// connect.
type ResourceMapService struct{ c *Client }

// Get gets the resource map in one call: GET /resource-map. It answers within
// 3 seconds. The key's member needs instances:Read; each other kind is on the
// map only where they may read it, and costs need billing:Read. A kind that
// could not be read in time is left out and named in Partial: call again for
// the rest. Traffic edges are measured between two of your own instances
// only.
// Scope: read.
func (s *ResourceMapService) Get(ctx context.Context, opts ...RequestOption) (*ResourceMap, error) {
	var out ResourceMap
	if err := s.c.Do(ctx, "GET", "/resource-map", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
