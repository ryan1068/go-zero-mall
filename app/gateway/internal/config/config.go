package config

import "github.com/zeromicro/go-zero/rest"

// Upstreams 是 gateway 代理的各 API 服务地址。
type Upstreams struct {
	UserAPI    string
	OrderAPI   string
	ProductAPI string
	MediaAPI   string
}

type Config struct {
	rest.RestConf
	Upstreams Upstreams
}
