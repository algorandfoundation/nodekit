package api

import (
	"io"
	"net/http"
	"time"
)

type HttpPkg struct {
	HttpPkgInterface
}

// Get performs a GET carrying the nodekit User-Agent. It is http.Get with that
// one addition: http.Get builds its request internally, leaving no place to
// set a header.
func (HttpPkg) Get(url string) (resp *http.Response, err error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	SetUserAgent(req)
	return http.DefaultClient.Do(req)
}

// postClient bounds every POST, so a service that stops answering can't
// leave a caller waiting forever. nodekit only POSTs small API requests;
// GETs keep using http.DefaultClient because they also download large files.
var postClient = &http.Client{Timeout: 15 * time.Second}

// Post performs a POST carrying the nodekit User-Agent, otherwise matching
// http.Post, but gives up after postClient's timeout.
func (HttpPkg) Post(url string, contentType string, body io.Reader) (resp *http.Response, err error) {
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	SetUserAgent(req)
	return postClient.Do(req)
}

var Http HttpPkg

type HttpPkgInterface interface {
	Get(url string) (resp *http.Response, err error)
	Post(url string, contentType string, body io.Reader) (resp *http.Response, err error)
}
