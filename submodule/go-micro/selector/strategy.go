package selector

import (
	"math/rand"
	"strconv"
	"sync"
	"time"

	"github.com/asim/go-micro/v3/registry"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// Random is a random strategy algorithm for node selection
func Random(services []*registry.Service) Next {
	nodes := make([]*registry.Node, 0, len(services))

	for _, service := range services {
		nodes = append(nodes, service.Nodes...)
	}

	return func() (*registry.Node, error) {
		if len(nodes) == 0 {
			return nil, ErrNoneAvailable
		}

		i := rand.Int() % len(nodes)
		return nodes[i], nil
	}
}

// RoundRobin is a roundrobin strategy algorithm for node selection
func RoundRobin(services []*registry.Service) Next {
	nodes := make([]*registry.Node, 0, len(services))

	for _, service := range services {
		nodes = append(nodes, service.Nodes...)
	}

	var i = rand.Int()
	var mtx sync.Mutex

	return func() (*registry.Node, error) {
		if len(nodes) == 0 {
			return nil, ErrNoneAvailable
		}

		mtx.Lock()
		node := nodes[i%len(nodes)]
		i++
		mtx.Unlock()

		return node, nil
	}
}

func NacosWeightStrategy(services []*registry.Service) Next {
	nodes := make([]*registry.Node, 0)
	weights := make([]float64, 0)
	sum := float64(0)

	for _, service := range services {
		//log.Println("service meta =", service.Metadata)
		weight, err := strconv.ParseFloat(service.Metadata["Weight"], 64)
		if err != nil {
			continue
		}
		sum = sum + weight
		nodes = append(nodes, service.Nodes[0])
		weights = append(weights, sum)
	}

	return func() (*registry.Node, error) {
		nodeCnt := len(nodes)
		if nodeCnt == 0 {
			return nil, ErrNoneAvailable
		}

		rate := rand.Float64() * sum
		// log.Printf("rate = %f, weights = %+v, nodes = %+v", rate, weights, nodes)
		low := 0
		high := nodeCnt - 1
		for low <= high {
			mid := (low + high) / 2
			distance := weights[mid]
			if distance < rate {
				low = mid + 1
			} else if distance > rate {
				high = mid - 1
			} else {
				low = mid
				break
			}
		}
		// log.Printf("select idx = %d, node =%+v", low, nodes[low])
		return nodes[low], nil
	}
}
