# gocrawl
Web crawler implemented in Go

**``internal/crawler/crawl.go``**:
  Get function calls http.Get() and makes an http request to the requested url and returns a pointer to *http.Response and an error, after downloading the page we read the body with io.ReadAll() and reads the body as bites and then we convert bytes to string string(body) and print it out into the terminal.
