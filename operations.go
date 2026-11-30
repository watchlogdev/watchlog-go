// Code generated from the Watchlog OpenAPI document. DO NOT EDIT.

package watchlog

import "context"

// CheckProduct — Check the price now. Asks for a check right away (1 credit), at most once per 5 minutes; earlier calls return the product unchanged. A paused product has to be resumed first. The check runs in the background; with wait=true the answer waits for it. Read last_e…
//
// POST /products/{id}/check
func (c *Client) CheckProduct(ctx context.Context, params *CheckProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["check_product"], params.params(), options)
}

// DeleteProduct — Stop tracking a product. Removes the product and its price history.
//
// DELETE /products/{id}
func (c *Client) DeleteProduct(ctx context.Context, params *DeleteProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["delete_product"], params.params(), options)
}

// GetAccount — Plan and remaining credits. Your plan, the credits left (monthly allowance and packs), how many products you track and the credits they use per month, the credits each alert email costs, the days of history you can read and, on the free plan, the API and MCP requests…
//
// GET /account
func (c *Client) GetAccount(ctx context.Context, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_account"], nil, options)
}

// GetProduct — Get a product and its price history. The product's latest state and every price read of the period, oldest first. The history covers every read of this reference on this marketplace, including those made before you added it, so a product added today can come with months of pr…
//
// GET /products/{id}
func (c *Client) GetProduct(ctx context.Context, params *GetProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_product"], params.params(), options)
}

// GetWatchHistory — Price history of any watch. Every price Watchlog read for a reference or listing id in a currency over the period, whoever tracks it, oldest first, with the lowest, highest and average of those prices. A model with filters (126610LN:used:europe) has its own history,…
//
// GET /history
func (c *Client) GetWatchHistory(ctx context.Context, params *GetWatchHistoryParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_watch_history"], params.params(), options)
}

// ListProducts — List tracked products. Your watchlist, newest first, with each product's latest state and its recent prices (trend). Filter with watch_id (and marketplace) to know if a product is tracked, or with filter to get the same lists as the app's tabs.
//
// GET /products
func (c *Client) ListProducts(ctx context.Context, params *ListProductsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_products"], params.params(), options)
}

// SearchWatches — Search watches. Watch models matching the keywords first (watch_id is their reference number, price the lowest asking price last seen across the whole market), then current listings (watch_id is the listing id, price its asking price), to find what to tra…
//
// GET /search
func (c *Client) SearchWatches(ctx context.Context, params *SearchWatchesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["search_watches"], params.params(), options)
}

// TrackProduct — Track a watch. Adds a watch to your watchlist: a model by its reference number (126610LN), priced at the lowest asking price among the current listings that match its filters, with how many there are as stock; or one listing by its id (id49860660) or its…
//
// POST /products
func (c *Client) TrackProduct(ctx context.Context, params *TrackProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["track_product"], params.params(), options)
}

// UpdateProduct — Change alerts and checks. Target price, drop alerts, check interval, or pause. Send only what changes. On the free plan, alerts (price drop, back on the market, target price) email for the first 5 products added among the active ones with an alert set; the others s…
//
// PATCH /products/{id}
func (c *Client) UpdateProduct(ctx context.Context, params *UpdateProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["update_product"], params.params(), options)
}

// ClearTargetPrice — Remove the target price of a product. UpdateProduct never sends null, so it cannot do this.
//
// PATCH /products/{id} with the body {"target_price": null}
func (c *Client) ClearTargetPrice(ctx context.Context, id string, options ...RequestOption) (*Response, error) {
	values := make([]param, 0, 2)
	if id != "" {
		values = append(values, param{"id", id})
	}
	values = append(values, param{"target_price", jsonNull{}})
	return c.call(ctx, endpoints["update_product"], values, options)
}

// endpoints lists every documented operation by its snake_case name.
var endpoints = map[string]endpoint{
	"check_product":     {path: "/products/{id}/check", methods: []string{"POST"}, json: true, required: []string{"id"}},
	"delete_product":    {path: "/products/{id}", methods: []string{"DELETE"}, json: true, required: []string{"id"}},
	"get_account":       {path: "/account", methods: []string{"GET"}, json: true, required: []string{}},
	"get_product":       {path: "/products/{id}", methods: []string{"GET"}, json: true, required: []string{"id"}},
	"get_watch_history": {path: "/history", methods: []string{"GET"}, json: true, required: []string{"watch_id"}},
	"list_products":     {path: "/products", methods: []string{"GET"}, json: true, required: []string{}},
	"search_watches":    {path: "/search", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"track_product":     {path: "/products", methods: []string{"POST"}, json: true, required: []string{"product"}},
	"update_product":    {path: "/products/{id}", methods: []string{"PATCH"}, json: true, required: []string{"id"}},
}
