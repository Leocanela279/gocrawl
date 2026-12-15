package main

import (
	"os"

	"github.com/Leocanela279/gocrawl/internal/crawler"
)

func main() {
	url := os.Args[1]

	crawler.Get(url)
}
