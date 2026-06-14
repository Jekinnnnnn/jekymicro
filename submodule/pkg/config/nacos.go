package config

type ServiceConfig struct {
	HttpServer HttpServerConfig `yaml:"HttpServer"`
	GrpcServer GrpcServerConfig `yaml:"GrpcServer"`
}

type HttpServerConfig struct {
	TimeOut int64 `yaml:"TimeOut"`

	Prometheus  PrometheusConfig  `yaml:"Prometheus"`  // 监控上报
	Ratelimiter RatelimiterConfig `yaml:"Ratelimiter"` // 限流
	Gobreaker   GobreakerConfig   `yaml:"Gobreaker"`   // 熔断
	Opentracing OpentracingConfig `yaml:"Opentracing"` // 链路跟踪
}

type GrpcServerConfig struct {
	TimeOut int64 `yaml:"TimeOut"`

	Prometheus  PrometheusConfig  `yaml:"Prometheus"`  // 监控上报
	Ratelimiter RatelimiterConfig `yaml:"Ratelimiter"` // 限流
	Gobreaker   GobreakerConfig   `yaml:"Gobreaker"`   // 熔断
	Opentracing OpentracingConfig `yaml:"Opentracing"` // 链路跟踪
}

type PrometheusConfig struct {
	Addr string `yaml:"Addr"` // listener
}

type RatelimiterConfig struct {
	Rate     float64 `yaml:"Rate"`
	Capacity int64   `yaml:"Capacity"`
}

type GobreakerConfig struct {
	Name       string `yaml:"Name"`
	MaxRequest int64  `yaml:"MaxRequest"` // 熔断halfOpen，可放行的最大请求数量
	Interval   int64  `yaml:"Interval"`   // 熔断closed，每一代CB的统计周期为Interval秒
	Timeout    int64  `yaml:"Timeout"`    // 熔断open，拒绝请求Timeout秒，之后会转为halfOpen
	TripCount  int64  `yaml:"TripCount"`  // 熔断closed，每一代CB内累计失败次数上限，达到TripCount会转为open
}

type OpentracingConfig struct {
	Addr string `yaml:"Addr"`
}
