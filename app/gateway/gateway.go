package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"gateway/internal/config"
	"gateway/internal/proxy"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/trace"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/gateway.yaml", "config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	if endpoint := os.Getenv("JAEGER_ENDPOINT"); endpoint != "" {
		c.Telemetry = trace.Config{Endpoint: endpoint, Batcher: "jaeger", Sampler: 1.0}
	}

	handler, err := proxy.New(proxy.Options{
		UserAPI:    c.Upstreams.UserAPI,
		OrderAPI:   c.Upstreams.OrderAPI,
		ProductAPI: c.Upstreams.ProductAPI,
		MediaAPI:   c.Upstreams.MediaAPI,
		Timeout:    time.Duration(c.Timeout) * time.Millisecond,
		MaxBytes:   c.MaxBytes,
	})
	if err != nil {
		logx.Must(err)
	}

	server := rest.MustNewServer(c.RestConf, rest.WithNotFoundHandler(handler))
	defer server.Stop()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
