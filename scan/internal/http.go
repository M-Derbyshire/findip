package internal

import "net/http"

var (
	HttpGet func(url string) (resp *http.Response, err error) // Function that issues a GET to the specified URL
)

func init() {
	HttpGet = http.Get
}
