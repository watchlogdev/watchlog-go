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
	response, err := client.SearchWatches(ctx, &watchlog.SearchWatchesParams{Query: "submariner"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
