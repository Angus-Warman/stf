package main

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Angus-Warman/stf"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestHTTPDemo(t *testing.T) {
	t.Setenv("PORT", "8668")
	t.Setenv("HOST", "127.0.0.1")

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		stf.HTTPString(w, "Hello World")
	})

	logs := &lockedBuffer{}
	opts := stf.HTTPOptions{
		Port:   8668,
		Logger: log.New(logs, "demo: ", 0),
	}

	go func() {
		stf.HTTPServe(mux, opts)
	}()

	var res *http.Response
	var err error
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		res, err = http.Get("http://127.0.0.1:8668")
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
			t.Errorf("stop demo server: %v", err)
		}

		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if strings.Contains(logs.String(), "demo: goodbye\n") {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Error("demo server did not shut down")
	})

	body, err := stf.HTTPReadBody(res)

	if err != nil {
		t.Fatal(err)
	}

	bodyText := string(body)

	if bodyText != "Hello World" {
		t.Fatalf("expected Hello World, got %v", bodyText)
	}

	logged := logs.String()

	if !strings.Contains(logged, "demo: GET /\n") {
		t.Fatalf("expected request in custom logger output, got %q", logged)
	}
}
