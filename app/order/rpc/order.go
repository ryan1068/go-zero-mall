package main

import (
	"flag"
	"fmt"
	"os"

	"go-zero-mall/order-rpc/internal/config"
	"go-zero-mall/order-rpc/internal/logic"
	"go-zero-mall/order-rpc/internal/server"
	"go-zero-mall/order-rpc/internal/svc"
	"go-zero-mall/order-rpc/pb/order"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/trace"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/order.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	if endpoint := os.Getenv("JAEGER_ENDPOINT"); endpoint != "" {
		c.Telemetry = trace.Config{Endpoint: endpoint, Batcher: "jaeger", Sampler: 1.0}
	}

	ctx := svc.NewServiceContext(c)
	logic.StartTimeoutJob(ctx)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		order.RegisterOrderServer(grpcServer, server.NewOrderServer(ctx))

		// gateway 依赖 gRPC reflection 发现方法，pro 模式也必须注册
		reflection.Register(grpcServer)
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
