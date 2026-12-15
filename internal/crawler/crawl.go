package crawler

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func Get(url string) {
	if url == "" {
		log.Fatal("incorrect url format")
	}

	if !strings.Contains(url, "http") || !strings.Contains(url, "https") {
		log.Fatal("incorrect url format")
	}
	res, err := http.Get(url)

	if err != nil {
		log.Fatal(err.Error())
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err.Error())
	}

	fmt.Println(string(body))
}
