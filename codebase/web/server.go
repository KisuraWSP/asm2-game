package web

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"
)

type Incoming struct {
	request *http.Request
	body    string
}

func (i *Incoming) Method() string           { return i.request.Method }
func (i *Incoming) Path() string             { return i.request.URL.Path }
func (i *Incoming) Query(key string) string  { return i.request.URL.Query().Get(key) }
func (i *Incoming) Header(key string) string { return i.request.Header.Get(key) }
func (i *Incoming) Body() string             { return i.body }
func (i *Incoming) Cancelled() bool          { return i.request.Context().Err() != nil }

type Reply struct {
	status  int
	body    string
	headers http.Header
}

func Text(status int, body string) *Reply {
	return &Reply{status, body, http.Header{"Content-Type": {"text/plain; charset=utf-8"}}}
}
func JSON(status int, body string) *Reply {
	return Text(status, body).Header("Content-Type", "application/json")
}
func (r *Reply) Header(key, value string) *Reply {
	headers := r.headers.Clone()
	headers.Set(key, value)
	return &Reply{r.status, r.body, headers}
}

type Server struct {
	server  *http.Server
	address string
}

// Listen starts serving before returning. Use 127.0.0.1:0 for a local port.
func Listen(address string, handler func(*Incoming) *Reply) (*Server, error) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	s := &http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := readBody(r.Body)
		if err != nil {
			if err == errTooLarge {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "cannot read request body", http.StatusBadRequest)
			}
			return
		}
		reply := handler(&Incoming{r, body})
		if reply == nil || reply.status < 200 || reply.status > 599 {
			http.Error(w, "invalid handler response", 500)
			return
		}
		for key, values := range reply.headers {
			w.Header()[key] = values
		}
		w.WriteHeader(reply.status)
		io.WriteString(w, reply.body)
	})
	go s.Serve(listener)
	return &Server{s, listener.Addr().String()}, nil
}

func (s *Server) URL() string { return "http://" + s.address }
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.server.Shutdown(ctx); err != nil {
		s.server.Close()
		return err
	}
	return nil
}
