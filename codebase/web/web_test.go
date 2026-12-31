package web

import (
	"asm2/codebase/kit"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOverlapCancelAndTimeout(t *testing.T) {
	started := make(chan struct{}, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	req := Get(server.URL)
	first, second := req.Async(), req.Async()
	defer first.Cancel()
	defer second.Cancel()
	for range 2 {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("requests did not overlap")
		}
	}
	if first.Ready() || first.WaitFor(1) {
		t.Fatal("pending request reported ready")
	}
	first.Cancel()
	if !first.WaitFor(2000) || !errors.Is(first.Await().err, context.Canceled) {
		t.Fatal("cancellation did not interrupt HTTP")
	}
	if second.Ready() {
		t.Fatal("cancelled sibling")
	}
	second.Cancel()
	if second.Await() != second.Await() {
		t.Fatal("await did not reuse result")
	}
	if !errors.Is(req.Timeout(50).Send().err, context.DeadlineExceeded) {
		t.Fatal("timeout ignored")
	}
}

func TestVerbsAndCopies(t *testing.T) {
	server, err := Listen("127.0.0.1:0", func(i *Incoming) *Reply {
		return Text(200, i.Method()+":"+i.Body()+":"+i.Query("q")+":"+i.Header("X-Test")).Header("X-Path", i.Path())
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	u := server.URL() + "/test?q=original"
	base := Get(u)
	for method, req := range map[string]Request{
		"GET": base, "POST": Post(u, ""), "DELETE": Delete(u), "PATCH": Patch(u, ""), "PUT": Put(u, ""),
	} {
		res := req.Query("q", "x & y").Header("X-Test", "ok").Body("payload").Send()
		if !res.OK() || res.Body() != method+":payload:x & y:ok" || res.Header("x-path") != "/test" {
			t.Fatal(res.Error(), res.Body())
		}
	}
	if base.Send().Body() != "GET::original:" {
		t.Fatal("builder mutated")
	}
}

func TestBodyLimit(t *testing.T) {
	payload := strings.Repeat("a", maxBody+1)
	server, err := Listen("127.0.0.1:0", func(i *Incoming) *Reply { return Text(200, payload) })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if res := Get(server.URL()).Send(); res.OK() || res.err != errTooLarge || res.Body() != "" {
		t.Fatal("oversized response accepted")
	}
	if Post(server.URL(), payload).Send().Status() != 413 {
		t.Fatal("oversized request accepted")
	}
}

func TestAsyncPanic(t *testing.T) {
	f := Async(func(*kit.Worker) int { panic("failed") })
	defer func() {
		if recover() != "failed" {
			t.Error("panic lost")
		}
	}()
	f.Await()
}
