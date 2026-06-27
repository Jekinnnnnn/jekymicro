module github.com/jekymicro/jekymicro

go 1.25.8

require (
	github.com/asim/go-micro/v3 v3.7.1
	github.com/fsnotify/fsnotify v1.9.0
	github.com/gofrs/flock v0.8.1
	github.com/jekymicro/jekymicro/submodule/pkg v0.0.0
	github.com/panjf2000/ants/v2 v2.11.0
	go.uber.org/zap v1.27.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/google/uuid v1.2.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/miekg/dns v1.1.43 // indirect
	github.com/oxtoacart/bpool v0.0.0-20190530202638-03653db5a59c // indirect
	github.com/patrickmn/go-cache v2.1.0+incompatible // indirect
	github.com/pkg/errors v0.9.1 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	golang.org/x/net v0.0.0-20210510120150-4163338589ed // indirect
	golang.org/x/sync v0.3.0 // indirect
	golang.org/x/sys v0.13.0 // indirect
	golang.org/x/text v0.3.6 // indirect
	google.golang.org/protobuf v1.36.4 // indirect
)

replace (
	github.com/asim/go-micro/v3 => ./submodule/go-micro
	github.com/jekymicro/jekymicro/submodule/pkg => ./submodule/pkg
	github.com/nacos-group/nacos-sdk-go/v2 => ./submodule/nacos-sdk
)
