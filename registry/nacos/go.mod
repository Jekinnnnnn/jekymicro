module github.com/jekymicro/jekymicro/registry/nacos

go 1.25.8

require (
	github.com/asim/go-micro/plugins/registry/nacos/v3 v3.0.0-00010101000000-000000000000
	github.com/asim/go-micro/v3 v3.7.1
	github.com/hashicorp/go-version v1.7.0
	github.com/jekymicro/jekymicro v0.0.0
	github.com/nacos-group/nacos-sdk-go/v2 v2.0.0
)

replace (
	github.com/asim/go-micro/plugins/registry/nacos/v3 => ../../submodule/go-micro/plugins/registry/nacos
	github.com/asim/go-micro/v3 => ../../submodule/go-micro
	github.com/jekymicro/jekymicro => ../..
	github.com/nacos-group/nacos-sdk-go/v2 => ../../submodule/nacos-sdk
)
