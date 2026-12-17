// Package proxy 提供 HTTP 反向代理，将 /api/* 按服务前缀转发到对应 API。
package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Options 配置网关反向代理。
type Options struct {
	UserAPI    string
	OrderAPI   string
	ProductAPI string
	MediaAPI   string
	Timeout    time.Duration
	MaxBytes   int64
}

type route struct {
	service string
	path    string
}

// Handler 是网关的 HTTP 入口，按路径把请求转发到对应 API。
type Handler struct {
	targets  map[string]*url.URL
	proxy    *httputil.ReverseProxy
	timeout  time.Duration
	maxBytes int64
}

// New 创建代理处理器。
func New(opts Options) (*Handler, error) {
	targets := make(map[string]*url.URL, 4)
	for service, raw := range map[string]string{
		"user":    opts.UserAPI,
		"order":   opts.OrderAPI,
		"product": opts.ProductAPI,
		"media":   opts.MediaAPI,
	} {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("invalid %s upstream %q", service, raw)
		}
		targets[service] = u
	}

	h := &Handler{
		targets:  targets,
		timeout:  opts.Timeout,
		maxBytes: opts.MaxBytes,
	}

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: time.Second,
	}

	rp := &httputil.ReverseProxy{
		Transport: transport,
		Director: func(req *http.Request) {
			target, ok := resolveRoute(req.URL.Path)
			if !ok {
				return
			}
			upstream := targets[target.service]
			req.URL.Scheme = upstream.Scheme
			req.URL.Host = upstream.Host
			req.URL.Path = target.path
			req.URL.RawPath = ""
			req.Host = upstream.Host
			if req.Header.Get("X-Real-IP") == "" {
				req.Header.Set("X-Real-IP", remoteIP(req.RemoteAddr))
			}
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, context.Canceled) {
				logx.WithContext(r.Context()).Infof("gateway proxy canceled: %s %s", r.Method, r.URL.Path)
				return
			}
			logx.WithContext(r.Context()).Errorf("gateway proxy error: %s %s: %v", r.Method, r.URL.Path, err)
			httpx.WriteJsonCtx(r.Context(), w, http.StatusBadGateway, map[string]any{
				"code": http.StatusBadGateway,
				"msg":  "服务暂不可用",
			})
		},
	}
	h.proxy = rp
	return h, nil
}

// ServeHTTP 实现 http.Handler。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			logx.Errorf("gateway panic: %s %s: %v", r.Method, r.URL.Path, rec)
			httpx.WriteJsonCtx(r.Context(), w, http.StatusInternalServerError, map[string]any{
				"code": http.StatusInternalServerError,
				"msg":  "服务器内部错误",
			})
		}
	}()

	if _, ok := resolveRoute(r.URL.Path); !ok {
		httpx.WriteJsonCtx(r.Context(), w, http.StatusNotFound, map[string]any{
			"code": http.StatusNotFound,
			"msg":  "资源不存在",
		})
		return
	}

	if h.maxBytes > 0 {
		if r.ContentLength > h.maxBytes {
			httpx.WriteJsonCtx(r.Context(), w, http.StatusRequestEntityTooLarge, map[string]any{
				"code": http.StatusRequestEntityTooLarge,
				"msg":  "请求体过大",
			})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, h.maxBytes)
	}

	if h.timeout > 0 {
		ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
		defer cancel()
		r = r.WithContext(ctx)
	}

	h.proxy.ServeHTTP(w, r)
}

// resolveRoute 把 /api/<service>/... 映射到对应服务的 API 路径，同时兼容旧的 gateway 路径。
func resolveRoute(path string) (route, bool) {
	switch {
	case path == "/api/user":
		return route{service: "user", path: "/"}, true
	case strings.HasPrefix(path, "/api/user/"):
		return route{service: "user", path: "/" + strings.TrimPrefix(path, "/api/user/")}, true
	case path == "/api/order":
		return route{service: "order", path: "/"}, true
	case strings.HasPrefix(path, "/api/order/"):
		return route{service: "order", path: "/" + strings.TrimPrefix(path, "/api/order/")}, true
	case path == "/api/product":
		return route{service: "product", path: "/"}, true
	case strings.HasPrefix(path, "/api/product/"):
		return route{service: "product", path: "/" + strings.TrimPrefix(path, "/api/product/")}, true
	case path == "/api/media":
		return route{service: "media", path: "/"}, true
	case strings.HasPrefix(path, "/api/media/"):
		return route{service: "media", path: "/" + strings.TrimPrefix(path, "/api/media/")}, true

	// 兼容旧 gateway 的直映射路径
	case path == "/user":
		return route{service: "user", path: "/"}, true
	case strings.HasPrefix(path, "/user/"):
		return route{service: "user", path: path}, true
	case path == "/order/create":
		return route{service: "order", path: "/orders"}, true
	case strings.HasPrefix(path, "/order/"):
		return route{service: "order", path: path}, true
	case path == "/product/categories":
		return route{service: "product", path: "/categories"}, true
	case path == "/product/products":
		return route{service: "product", path: "/products"}, true
	case strings.HasPrefix(path, "/product/"):
		return route{service: "product", path: path}, true
	}

	return route{}, false
}

func remoteIP(remoteAddr string) string {
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return host
	}
	return remoteAddr
}
