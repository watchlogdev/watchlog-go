// Code generated from the Watchlog OpenAPI document. DO NOT EDIT.

package watchlog

// CheckProductParams holds the parameters of CheckProduct (POST /products/{id}/check).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type CheckProductParams struct {
	// product_id returned when the product was added
	ID string `json:"id" api:"id,required"`
	// Answer once the check is done (up to 45 seconds) Default: false.
	Wait *bool `json:"wait" api:"wait"`
}

func (p *CheckProductParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	if p.Wait != nil {
		values = append(values, param{"wait", *p.Wait})
	}
	return values
}

// DeleteProductParams holds the parameters of DeleteProduct (DELETE /products/{id}).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type DeleteProductParams struct {
	// product_id returned when the product was added
	ID string `json:"id" api:"id,required"`
}

func (p *DeleteProductParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	return values
}

// GetProductParams holds the parameters of GetProduct (GET /products/{id}).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type GetProductParams struct {
	// product_id returned when the product was added
	ID string `json:"id" api:"id,required"`
	// History period in days. The free plan reads the last 30: history_days says which period was returned. Default: 90.
	Days *int64 `json:"days" api:"days"`
}

func (p *GetProductParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	if p.Days != nil {
		values = append(values, param{"days", *p.Days})
	}
	return values
}

// GetWatchHistoryParams holds the parameters of GetWatchHistory (GET /history).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type GetWatchHistoryParams struct {
	// watch reference number (126610LN), optionally narrowed to a condition and sellers' region (126610LN:used:europe), or listing id (id49860660)
	WatchID string `json:"watch_id" api:"watch_id,required"`
	// Currency of the prices: com (USD), eu (EUR), co.uk (GBP) Allowed values: com, eu, co.uk. Default: "com".
	Marketplace *string `json:"marketplace" api:"marketplace"`
	// History period in days. The free plan reads the last 30: history_days says which period was returned. Default: 90.
	Days *int64 `json:"days" api:"days"`
}

func (p *GetWatchHistoryParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 3)
	if p.WatchID != "" {
		values = append(values, param{"watch_id", p.WatchID})
	}
	if p.Marketplace != nil {
		values = append(values, param{"marketplace", *p.Marketplace})
	}
	if p.Days != nil {
		values = append(values, param{"days", *p.Days})
	}
	return values
}

// ListProductsParams holds the parameters of ListProducts (GET /products).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type ListProductsParams struct {
	// Only this reference
	WatchID *string `json:"watch_id" api:"watch_id"`
	// Only watches priced in this currency Allowed values: com, eu, co.uk.
	Marketplace *string `json:"marketplace" api:"marketplace"`
	// Only the products of one of the app's watchlist filters. all: Every tracked product (default). drops: Cheaper now than when the product was added. target: At or below its target price. out_of_stock: No offer at the last check. attention: The last check didn't go through (last_error is set): no cred…
	Filter *string `json:"filter" api:"filter"`
	// Page number Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Products per page Default: 20.
	Limit *int64 `json:"limit" api:"limit"`
}

func (p *ListProductsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 5)
	if p.WatchID != nil {
		values = append(values, param{"watch_id", *p.WatchID})
	}
	if p.Marketplace != nil {
		values = append(values, param{"marketplace", *p.Marketplace})
	}
	if p.Filter != nil {
		values = append(values, param{"filter", *p.Filter})
	}
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	return values
}

// SearchWatchesParams holds the parameters of SearchWatches (GET /search).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type SearchWatchesParams struct {
	// Keywords
	Query string `json:"query" api:"query,required"`
	// Currency of the prices: com (USD), eu (EUR), co.uk (GBP) Allowed values: com, eu, co.uk. Default: "com".
	Marketplace *string `json:"marketplace" api:"marketplace"`
}

func (p *SearchWatchesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.Query != "" {
		values = append(values, param{"query", p.Query})
	}
	if p.Marketplace != nil {
		values = append(values, param{"marketplace", *p.Marketplace})
	}
	return values
}

// TrackProductParams holds the parameters of TrackProduct (POST /products).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type TrackProductParams struct {
	// Reference number (126610LN), with its filters if any (126610LN:used:europe), listing id (id49860660) or listing link
	Product string `json:"product" api:"product,required"`
	// Currency of the prices: com (USD), eu (EUR), co.uk (GBP) Allowed values: com, eu, co.uk. Default: "com".
	Marketplace *string `json:"marketplace" api:"marketplace"`
	// Email the owner when the price goes at or below this amount (on the free plan, for the first 5 products with an alert). null removes it.
	TargetPrice *float64 `json:"target_price" api:"target_price"`
	// Minutes between two checks (1440 = daily). Checks faster than daily need a plan or a credit pack: every 60 minutes with a pack or Starter, 30 with Pro, 5 with Business. Default: 1440.
	IntervalMinutes *int64 `json:"interval_minutes" api:"interval_minutes"`
	// Answer once the first check is done (up to 45 seconds) Default: false.
	Wait *bool `json:"wait" api:"wait"`
}

func (p *TrackProductParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 5)
	if p.Product != "" {
		values = append(values, param{"product", p.Product})
	}
	if p.Marketplace != nil {
		values = append(values, param{"marketplace", *p.Marketplace})
	}
	if p.TargetPrice != nil {
		values = append(values, param{"target_price", *p.TargetPrice})
	}
	if p.IntervalMinutes != nil {
		values = append(values, param{"interval_minutes", *p.IntervalMinutes})
	}
	if p.Wait != nil {
		values = append(values, param{"wait", *p.Wait})
	}
	return values
}

// UpdateProductParams holds the parameters of UpdateProduct (PATCH /products/{id}).
// Required fields are plain values; optional fields are pointers (use watchlog.String, watchlog.Float, watchlog.Bool) or nil slices and maps.
type UpdateProductParams struct {
	// product_id returned when the product was added
	ID string `json:"id" api:"id,required"`
	// Email the owner when the price goes at or below this amount (on the free plan, for the first 5 products with an alert). null removes it.
	TargetPrice *float64 `json:"target_price" api:"target_price"`
	// Minutes between two checks (1440 = daily). Checks faster than daily need a plan or a credit pack: every 60 minutes with a pack or Starter, 30 with Pro, 5 with Business.
	IntervalMinutes *int64 `json:"interval_minutes" api:"interval_minutes"`
	// Email when the price drops or the product is back on the market (on the free plan, for the first 5 products with an alert)
	AlertOnDrop *bool `json:"alert_on_drop" api:"alert_on_drop"`
	// Stop checking (and charging) for now; false resumes, unless our team paused it (paused_by_team)
	Paused *bool `json:"paused" api:"paused"`
}

func (p *UpdateProductParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 5)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	if p.TargetPrice != nil {
		values = append(values, param{"target_price", *p.TargetPrice})
	}
	if p.IntervalMinutes != nil {
		values = append(values, param{"interval_minutes", *p.IntervalMinutes})
	}
	if p.AlertOnDrop != nil {
		values = append(values, param{"alert_on_drop", *p.AlertOnDrop})
	}
	if p.Paused != nil {
		values = append(values, param{"paused", *p.Paused})
	}
	return values
}
