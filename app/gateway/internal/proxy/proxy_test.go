package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type captured struct {
	method string
	path   string
	query  string
	header http.Header
	body   string
}

func newUpstream(t *testing.T, rec *captured) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*rec = captured{
			method: r.Method,
			path:   r.URL.Path,
			query:  r.URL.RawQuery,
			header: r.Header.Clone(),
			body:   string(body),
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"msg":"ok"}`))
	}))
}

func newTestHandler(t *testing.T, upstream string) *Handler {
	t.Helper()
	h, err := New(Options{
		UserAPI:    upstream,
		OrderAPI:   upstream,
		ProductAPI: upstream,
		MediaAPI:   upstream,
		Timeout:    time.Second,
		MaxBytes:   1024,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return h
}

func TestResolveRoute(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		want      route
		wantFound bool
	}{
		{name: "api user", path: "/api/user/user/login", want: route{service: "user", path: "/user/login"}, wantFound: true},
		{name: "api user exact", path: "/api/user", want: route{service: "user", path: "/"}, wantFound: true},
		{name: "api order", path: "/api/order/orders", want: route{service: "order", path: "/orders"}, wantFound: true},
		{name: "api product", path: "/api/product/product/10", want: route{service: "product", path: "/product/10"}, wantFound: true},
		{name: "api media", path: "/api/media/files/a.png", want: route{service: "media", path: "/files/a.png"}, wantFound: true},
		{name: "api prefix boundary", path: "/api/userfoo/x", wantFound: false},
		{name: "legacy user", path: "/user/login", want: route{service: "user", path: "/user/login"}, wantFound: true},
		{name: "legacy order get", path: "/order/1", want: route{service: "order", path: "/order/1"}, wantFound: true},
		{name: "legacy order create", path: "/order/create", want: route{service: "order", path: "/orders"}, wantFound: true},
		{name: "legacy product categories", path: "/product/categories", want: route{service: "product", path: "/categories"}, wantFound: true},
		{name: "legacy product products", path: "/product/products", want: route{service: "product", path: "/products"}, wantFound: true},
		{name: "legacy product id", path: "/product/10", want: route{service: "product", path: "/product/10"}, wantFound: true},
		{name: "unknown api", path: "/api/unknown/x", wantFound: false},
		{name: "unknown legacy", path: "/health", wantFound: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resolveRoute(tt.path)
			if ok != tt.wantFound {
				t.Fatalf("resolveRoute(%q) found = %v, want %v", tt.path, ok, tt.wantFound)
			}
			if ok && got != tt.want {
				t.Fatalf("resolveRoute(%q) = %+v, want %+v", tt.path, got, tt.want)
			}
		})
	}
}

func TestHandler_ProxyRewritesPathAndForwardsHeaders(t *testing.T) {
	var got captured
	upstream := newUpstream(t, &got)
	defer upstream.Close()

	h := newTestHandler(t, upstream.URL)

	req := httptest.NewRequest(http.MethodPost, "/api/order/orders?page=1&page_size=2", strings.NewReader(`{"address_id":1}`))
	req.Header.Set("Authorization", "Bearer token-123")
	req.Header.Set("X-Real-IP", "203.0.113.9")
	req.Header.Set("X-Request-Id", "req-1")
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", w.Code, w.Body.String())
	}
	if got.method != http.MethodPost {
		t.Errorf("method = %q, want POST", got.method)
	}
	if got.path != "/orders" {
		t.Errorf("upstream path = %q, want /orders", got.path)
	}
	if got.query != "page=1&page_size=2" {
		t.Errorf("upstream query = %q", got.query)
	}
	if got.header.Get("Authorization") != "Bearer token-123" {
		t.Errorf("Authorization = %q", got.header.Get("Authorization"))
	}
	if got.header.Get("X-Real-IP") != "203.0.113.9" {
		t.Errorf("X-Real-IP = %q", got.header.Get("X-Real-IP"))
	}
	if got.header.Get("X-Request-Id") != "req-1" {
		t.Errorf("X-Request-Id = %q", got.header.Get("X-Request-Id"))
	}
	if got.body != `{"address_id":1}` {
		t.Errorf("body = %q", got.body)
	}
}

func TestHandler_MediaPath(t *testing.T) {
	var got captured
	upstream := newUpstream(t, &got)
	defer upstream.Close()

	h := newTestHandler(t, upstream.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/media/files/pic.png", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got.path != "/files/pic.png" {
		t.Errorf("upstream path = %q, want /files/pic.png", got.path)
	}
}

func TestHandler_UnknownPathReturns404(t *testing.T) {
	var got captured
	upstream := newUpstream(t, &got)
	defer upstream.Close()

	h := newTestHandler(t, upstream.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/unknown/x", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if got.path != "" {
		t.Errorf("upstream should not be called, got path %q", got.path)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["code"] != float64(http.StatusNotFound) {
		t.Errorf("code = %v, want 404", body["code"])
	}
}

func TestHandler_BodyTooLargeReturns413(t *testing.T) {
	var got captured
	upstream := newUpstream(t, &got)
	defer upstream.Close()

	h := newTestHandler(t, upstream.URL)
	req := httptest.NewRequest(http.MethodPost, "/api/user/user/login", strings.NewReader(strings.Repeat("a", 2048)))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", w.Code)
	}
	if got.path != "" {
		t.Errorf("upstream should not be called, got path %q", got.path)
	}
}

func TestHandler_UpstreamFailureReturns502(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	upstream.Close()

	h := newTestHandler(t, upstream.URL)
	req := httptest.NewRequest(http.MethodGet, "/api/product/products", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", w.Code)
	}
}
