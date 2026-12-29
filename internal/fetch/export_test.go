package fetch

import "context"

// FindThroughProxy is Find for a machine that reaches the internet only through a proxy.
func (f *Fetcher) FindThroughProxy(ctx context.Context, address string) (*Found, error) {
	return f.find(ctx, address, "", nil, true)
}
