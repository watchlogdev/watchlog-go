package main

import (
	"context"
	"fmt"
	"log"

	"github.com/watchlogdev/watchlog-go"
)

func main() {
	client, err := watchlog.NewClient("", nil) // reads WATCHLOG_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.Request(ctx, "GET", "/account", nil)
	if apiError, ok := watchlog.IsAPIError(err); ok {
		log.Fatalf("HTTP %d: %s", apiError.StatusCode, apiError.Message)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
