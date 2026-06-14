package nacos

import (
	"fmt"
	"log"
	"net"
	"reflect"
	"sync"

	"github.com/asim/go-micro/v3/logger"
	"github.com/asim/go-micro/v3/registry"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

type watcher struct {
	n  *nacosRegistry
	wo registry.WatchOptions

	next chan *registry.Result
	exit chan bool

	sync.RWMutex
	services      map[string][]*registry.Service
	cacheServices map[string][]model.Instance
	param         *vo.SubscribeParam
	Doms          []string
}

func newWatcher(nr *nacosRegistry, opts ...registry.WatchOption) (registry.Watcher, error) {
	var wo registry.WatchOptions
	for _, o := range opts {
		o(&wo)
	}
	nw := watcher{
		n:             nr,
		wo:            wo,
		exit:          make(chan bool),
		next:          make(chan *registry.Result, 10),
		services:      make(map[string][]*registry.Service),
		cacheServices: make(map[string][]model.Instance),
		param:         new(vo.SubscribeParam),
		Doms:          make([]string, 0),
	}
	withContext := false
	if wo.Context != nil {
		if p, ok := wo.Context.Value(ContextRegSubServiceParam).(vo.SubscribeParam); ok {
			nw.param = &p
			withContext = ok
			nw.param.SubscribeCallback = nw.callBackHandle
			go nr.client.Subscribe(nw.param)
		}
	}
	if !withContext {
		param := vo.GetAllServiceInfoParam{}
		services, err := nr.client.GetAllServicesInfo(param)
		if err != nil {
			return nil, err
		}
		param.PageNo = 1
		param.PageSize = uint32(services.Count)
		services, err = nr.client.GetAllServicesInfo(param)
		if err != nil {
			return nil, err
		}
		nw.Doms = services.Doms
		for _, v := range nw.Doms {
			param := &vo.SubscribeParam{
				ServiceName:       v,
				SubscribeCallback: nw.callBackHandle,
			}
			go nr.client.Subscribe(param)
		}
	}

	return &nw, nil
}

func (nw *watcher) callBackHandle(services []model.Instance, err error) {
	if len(services) == 0 {
		return
	}
	if err != nil {
		logger.Error("nacos watcher call back handle error:%v", err)
		return
	}
	subscriberInstanceIDs := make(map[string]int)
	for idx, subscribeService := range services {
		instanceID := fmt.Sprintf("%s:%d", subscribeService.Ip, subscribeService.Port)
		services[idx].InstanceId = instanceID
		subscriberInstanceIDs[instanceID] = idx
		// subs exist cache miss create
	}
	serviceName := services[0].ServiceName
	createInstance := make([]model.Instance, 0)
	deleteInstance := make(map[int]model.Instance)
	updateInstance := make(map[int]model.Instance)
	nw.Lock()
	defer nw.Unlock()
	if cacheServices, ok := nw.cacheServices[serviceName]; !ok {
		createInstance = services
	} else {
		for idx, cacheService := range cacheServices {
			cacheInstanceID := cacheService.InstanceId
			if subServiceIdx, ok := subscriberInstanceIDs[cacheInstanceID]; !ok {
				// subs miss cache exist delete
				deleteInstance[idx] = cacheService
			} else {
				delete(subscriberInstanceIDs, cacheInstanceID)
				// subs and cache both exist
				if reflect.DeepEqual(services[subServiceIdx], cacheService) {
					// equal do nothing
					continue
				}
				// not equal update
				updateInstance[idx] = services[subServiceIdx]
			}
		}
		// left create
		for _, subServiceIdx := range subscriberInstanceIDs {
			createInstance = append(createInstance, services[subServiceIdx])
		}

		if len(deleteInstance) > 0 {
			for idx, instance := range deleteInstance {
				if instance.ServiceName != "" && instance.Ip != "" && instance.Port != 0 {
					log.Printf("nacos watcher del.name=%s,ip=%s,port=%d\n", instance.ServiceName, instance.Ip, instance.Port)
				}
				nw.next <- &registry.Result{Action: "delete", Service: buildRegistryService(&instance)}
				nw.cacheServices[serviceName][idx] = model.Instance{}
			}
		}

		if len(updateInstance) > 0 {
			for idx, instance := range updateInstance {
				log.Printf("nacos watcher update.name=%s,ip=%s,port=%d\n", instance.ServiceName, instance.Ip, instance.Port)
				nw.next <- &registry.Result{Action: "update", Service: buildRegistryService(&instance)}
				nw.cacheServices[serviceName][idx] = instance
			}
		}
	}
	if len(createInstance) > 0 {
		for _, instance := range createInstance {
			log.Printf("nacos watcher create.name=%s,ip=%s,port=%d\n", instance.ServiceName, instance.Ip, instance.Port)
			nw.next <- &registry.Result{Action: "create", Service: buildRegistryService(&instance)}
			nw.cacheServices[serviceName] = append(nw.cacheServices[serviceName], instance)
		}
	}
}

func buildRegistryService(v *model.Instance) (s *registry.Service) {
	nodes := make([]*registry.Node, 0)
	nodes = append(nodes, &registry.Node{
		Id:       v.InstanceId,
		Address:  net.JoinHostPort(v.Ip, fmt.Sprintf("%d", v.Port)),
		Metadata: v.Metadata,
	})
	s = &registry.Service{
		Name:     v.ServiceName,
		Version:  "latest",
		Metadata: v.Metadata,
		Nodes:    nodes,
	}
	return
}

func (nw *watcher) Next() (r *registry.Result, err error) {
	select {
	case <-nw.exit:
		return nil, registry.ErrWatcherStopped
	case r, ok := <-nw.next:
		if !ok {
			return nil, registry.ErrWatcherStopped
		}
		return r, nil
	}
}

func (nw *watcher) Stop() {
	select {
	case <-nw.exit:
		return
	default:
		close(nw.exit)
		if len(nw.Doms) > 0 {
			for _, v := range nw.Doms {
				param := &vo.SubscribeParam{
					ServiceName:       v,
					SubscribeCallback: nw.callBackHandle,
				}
				_ = nw.n.client.Unsubscribe(param)
			}
		} else {
			_ = nw.n.client.Unsubscribe(nw.param)
		}
	}
}
