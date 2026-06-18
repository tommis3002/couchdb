package couchdb

import "net/http"

// Interceptor defines a middleware hook for modifying requests and intercepting or monitoring responses natively.
type Interceptor func(req *http.Request, next http.RoundTripper) (*http.Response, error)

type interceptorTransport struct {
	interceptor Interceptor
	next        http.RoundTripper
}

// RoundTrip satisfies the http.RoundTripper interface gracefully.
func (it *interceptorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return it.interceptor(req, it.next)
}

// AddInterceptor enables developers to chain structural middlewares onto the CouchDB Client implementation.
// Every added Interceptor wraps the previous one. Meaning the last specified interceptor hits the execution stack first.
//
// This allows you to apply things like logging, metric tracking, custom backoff retries, or mutating documents
// before they persist over the network.
func (c *Client) AddInterceptor(i Interceptor) {
	if c.httpClient.Transport == nil {
		c.httpClient.Transport = http.DefaultTransport
	}
	
	c.httpClient.Transport = &interceptorTransport{
		interceptor: i,
		next:        c.httpClient.Transport,
	}
}
