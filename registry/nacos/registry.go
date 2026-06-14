package nacos

import (
	"strconv"
	"strings"

	"github.com/jekymicro/jekymicro/config"

	nacosRegistry "github.com/asim/go-micro/plugins/registry/nacos/v3"
	"github.com/asim/go-micro/v3/registry"
	nacosConstant "github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	goversion "github.com/hashicorp/go-version"
)

// RegistryArgs holds parameters for building a Nacos registry.
type RegistryArgs struct {
	Addrs      []string
	Namespace  string
	Group      string
	Weight     string
	ReportAddr string
}

// NewRegistry creates a Nacos registry from framework-friendly arguments.
func NewRegistry(args RegistryArgs) (registry.Registry, error) {
	clientConfig := nacosConstant.NewClientConfig(
		nacosConstant.WithNamespaceId(args.Namespace),
	)

	regArgs := buildRegistryArgs(args.Weight, args.ReportAddr)

	var opts []registry.Option
	if len(args.Addrs) > 0 {
		opts = append(opts, nacosRegistry.WithAddress(args.Addrs))
	}
	opts = append(opts, nacosRegistry.WithClientConfig(*clientConfig))
	if len(regArgs) > 0 {
		opts = append(opts, nacosRegistry.WithRegistryArgs(regArgs))
	}

	return nacosRegistry.NewRegistry(opts...), nil
}

func buildRegistryArgs(weight, reportAddr string) map[string]interface{} {
	args := make(map[string]interface{})
	if weight != "" {
		w, err := strconv.ParseFloat(weight, 64)
		if err == nil {
			args["Weight"] = w
		}
	}
	if reportAddr != "" {
		parts := strings.Split(reportAddr, ":")
		if len(parts) >= 2 {
			port, err := strconv.ParseUint(parts[1], 10, 64)
			if err == nil {
				args["ip"] = parts[0]
				args["port"] = port
			}
		}
	}
	return args
}

// GetServiceReportAddress extracts the Nacos-registered advertise address from a micro service.
func GetServiceReportAddress(srv interface{}) (string, bool) {
	// This is a convenience helper; actual implementation depends on go-micro internals.
	return "", false
}

// IsServiceTypeAndVersionMatch checks if a service node matches caller constraints.
func IsServiceTypeAndVersionMatch(serviceType, serviceVersion string, callLimit map[string]config.ServiceConfig) bool {
	if serviceType == "" {
		return false
	}
	nodeVer, err := goversion.NewVersion(serviceVersion)
	if err != nil {
		return false
	}
	cfg, ok := callLimit[serviceType]
	if !ok || len(cfg.Version) < 2 {
		return false
	}
	minVer, err := goversion.NewVersion(cfg.Version[0])
	if err != nil {
		return false
	}
	maxVer, err := goversion.NewVersion(cfg.Version[1])
	if err != nil {
		return false
	}
	if nodeVer.LessThan(minVer) || nodeVer.GreaterThan(maxVer) {
		return false
	}
	return true
}
