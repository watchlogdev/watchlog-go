// Package watchlog is the official Go SDK for the Watchlog API (https://www.watchlog.dev).
//
// Track watch prices, by reference number or single listing, with a scheduled watchlist, price history and alerts.
//
// Create one client and reuse it:
//
//	client, err := watchlog.NewClient("", nil) // reads WATCHLOG_API_KEY
//	response, err := client.SearchWatches(ctx, ...)
//
// Every documented endpoint has a typed method; Client.Request reaches any other path.
package watchlog
