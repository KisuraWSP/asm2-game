// Package web provides buffered HTTP requests and typed futures for asm2.
package web

import (
	"asm2/codebase/kit"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var errTooLarge = errors.New("body exceeds 8 MiB")

const maxBody = 8 << 20

func readBody(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBody {
		return "", errTooLarge
	}
	return string(data), nil
}

// Request builders are immutable. Deriving a request is safe even while
// another worker is sending the original.
type Request struct {
	method, address, body string
	headers               http.Header
	query                 url.Values
	timeout               time.Duration
}

func New(method, address string) Request {
	return Request{method: method, address: address, headers: make(http.Header), query: make(url.Values), timeout: 15 * time.Second}
}
func Get(address string) Request           { return New(http.MethodGet, address) }
func Post(address, body string) Request    { return New(http.MethodPost, address).Body(body) }
func Put(address, body string) Request     { return New(http.MethodPut, address).Body(body) }
func Patch(address, body string) Request   { return New(http.MethodPatch, address).Body(body) }
func Delete(address string) Request        { return New(http.MethodDelete, address) }
func (r Request) Body(body string) Request { r.body = body; return r }
func (r Request) JSON(body string) Request {
	return r.Body(body).Header("Content-Type", "application/json")
}
func (r Request) Header(name, value string) Request {
	r.headers = r.headers.Clone()
	r.headers.Set(name, value)
	return r
}
func (r Request) Query(key, value string) Request {
	r.query = url.Values(http.Header(r.query).Clone())
	r.query.Set(key, value)
	return r
}
func (r Request) Timeout(ms int) Request { r.timeout = time.Duration(ms) * time.Millisecond; return r }

type Response struct {
	status  int
	body    string
	headers http.Header
	err     error
}

func (r *Response) Status() int               { return r.status }
func (r *Response) Body() string              { return r.body }
func (r *Response) Header(name string) string { return r.headers.Get(name) }
func (r *Response) OK() bool                  { return r.err == nil && r.status >= 200 && r.status < 300 }
func (r *Response) Error() string {
	if r.err != nil {
		return r.err.Error()
	}
	if !r.OK() {
		return fmt.Sprintf("HTTP %d %s", r.status, http.StatusText(r.status))
	}
	return ""
}
func (r Request) Send() *Response { return r.send(context.Background()) }
func (r Request) Async() *Future[*Response] {
	return Async(func(w *kit.Worker) *Response { return r.send(w.Context()) })
}

func (r Request) send(parent context.Context) *Response {
	ctx, cancel := context.WithTimeout(parent, r.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.method, r.address, strings.NewReader(r.body))
	if err != nil {
		return &Response{err: err}
	}
	req.Header = r.headers.Clone()
	if len(r.query) > 0 {
		q := req.URL.Query()
		for k, values := range r.query {
			q[k] = values
		}
		req.URL.RawQuery = q.Encode()
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return &Response{err: err}
	}
	defer res.Body.Close()
	body, err := readBody(res.Body)
	return &Response{status: res.StatusCode, headers: res.Header, body: body, err: err}
}
