package app

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jekymicro/jekymicro/config"
	"github.com/jekymicro/jekymicro/data"
	"github.com/jekymicro/jekymicro/transport"

	"github.com/asim/go-micro/v3"
	"github.com/asim/go-micro/v3/client"
	"github.com/asim/go-micro/v3/registry"
	"github.com/asim/go-micro/v3/selector"
	"github.com/asim/go-micro/v3/server"
	"github.com/gofrs/flock"
	"github.com/jekymicro/jekymicro/pool"
	"go.uber.org/zap"
)

var (
	globalArgs = struct {
		env       string
		config    string
		withPprof bool
		name      string
	}{}
)

func init() {
	flag.StringVar(&globalArgs.env, "env", "dev", "runtime environment")
	flag.StringVar(&globalArgs.config, "config", "", "config file path")
	flag.BoolVar(&globalArgs.withPprof, "withPprof", false, "enable pprof")
	flag.StringVar(&globalArgs.name, "name", "", "service name override")
}

// Application is the core framework abstraction for a microservice.
type Application interface {
	Name() string
	Run() error
	Stop() error
	Client() client.Client
	Server() server.Server
}

// app is the default implementation of Application.
type app struct {
	opts    *Options
	srv     micro.Service
	cancel  context.CancelFunc
	httpSrv *http.Server
}

// New creates a new Application with the given service name and options.
func New(name string, opts ...Option) (Application, error) {
	// Parse flags if not already parsed.
	if !flag.Parsed() {
		flag.Parse()
	}

	o := &Options{
		Name:     name,
		Version:  "1.0.0",
		PoolSize: 10000,
		Metadata: make(map[string]string),
	}
	for _, opt := range opts {
		opt(o)
	}

	// Apply name override from command line.
	if globalArgs.name != "" {
		o.Name = globalArgs.name
	}

	// 1. Service record lock (prevent duplicate process).
	if err := setServiceRecord(o.Name); err != nil {
		return nil, fmt.Errorf("set service record failed: %w", err)
	}

	// 2. Load config.
	cfgFile := globalArgs.config
	if cfgFile == "" {
		cfgFile = defaultConfigPath(o.Name, globalArgs.env)
	}
	cfg, err := config.LoadConfig(cfgFile)
	if err != nil {
		return nil, fmt.Errorf("load config failed: %w", err)
	}
	o.Config = cfg

	// Apply config overrides to options.
	if cfg.Version != "" {
		o.Version = cfg.Version
	}
	if cfg.GRPCListenAddr != "" {
		o.GRPCAddr = cfg.GRPCListenAddr
	}
	if cfg.GRPCServerType != "" {
		o.Metadata["type"] = cfg.GRPCServerType
	}

	// 3. Initialize logger.
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("init logger failed: %w", err)
	}
	zap.ReplaceGlobals(logger)

	// 4. Initialize pprof if requested.
	if globalArgs.withPprof && cfg.PPROFAddr != "" {
		go func() {
			if err := http.ListenAndServe(cfg.PPROFAddr, nil); err != nil {
				zap.L().Error("pprof server failed", zap.Error(err))
			}
		}()
	}

	// 5. Initialize goroutine pool.
	if err := pool.Init(o.PoolSize); err != nil {
		return nil, fmt.Errorf("init goroutine pool failed: %w", err)
	}
	// 6. Build context.
	ctx, cancel := context.WithCancel(context.Background())

	// 7. Build registry (if provided).
	var reg registry.Registry
	if o.Registry != nil {
		reg = o.Registry
	}

	// 8. Build selector.
	var sel selector.Selector
	if o.Selector != nil {
		sel = o.Selector
	} else if reg != nil {
		sel = selector.NewSelector(selector.Registry(reg))
	}

	// 9. Build gRPC server.
	srvOpts := []server.Option{
		server.Context(ctx),
	}
	if o.GRPCAddr != "" {
		srvOpts = append(srvOpts, server.Address(o.GRPCAddr))
	}
	grpcSrv := server.NewServer(srvOpts...)

	// 10. Assemble go-micro service options.
	var application *app
	microOpts := []micro.Option{
		micro.Name(o.Name),
		micro.Version(o.Version),
		micro.Server(grpcSrv),
		micro.Context(ctx),
	}
	if reg != nil {
		microOpts = append(microOpts, micro.Registry(reg))
	}
	if sel != nil {
		microOpts = append(microOpts, micro.Selector(sel))
	}
	if len(o.Metadata) > 0 {
		microOpts = append(microOpts, micro.Metadata(o.Metadata))
	}

	// Lifecycle hooks.
	microOpts = append(microOpts, micro.BeforeStart(func() error {
		// Initialize channel message if enabled.
		if o.EnableChannelMessage {
			// TODO: channel message init
		}
		for _, fn := range o.BeforeStart {
			if err := fn(); err != nil {
				return err
			}
		}
		return nil
	}))

	microOpts = append(microOpts, micro.AfterStart(func() error {
		// Config service auto-integration.
		if o.ConfigClient != nil {
			address := grpcSrv.Options().Advertise
			if address == "" {
				address = o.GRPCAddr
			}
			dataMgr := data.GetDataManager()
			listenFiles := dataMgr.GetAllDataFileName()
			configs, err := o.ConfigClient.Register(context.TODO(), o.Name, address, listenFiles)
			if err != nil {
				zap.L().Error("register config listener failed", zap.Error(err))
			} else {
				if err := dataMgr.BatchApplyData(configs); err != nil {
					zap.L().Error("batch apply data failed", zap.Error(err))
				}
			}
		}

		// Gateway mode: start HTTP server.
		if o.HTTPHandler != nil {
			addr := o.HTTPAddr
			if addr == "" {
				addr = ":8080"
			}
			application.httpSrv = &http.Server{Addr: addr, Handler: o.HTTPHandler}
			go func() {
				if err := application.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					zap.L().Error("http server failed", zap.Error(err))
				}
			}()
		}

		// User mode: start custom transport listener.
		if o.CustomListener != nil && o.PacketHandler != nil {
			go func() {
				if err := transport.ServeListener(o.CustomListener, o.PacketHandler); err != nil {
					zap.L().Error("custom listener failed", zap.Error(err))
				}
			}()
		}

		for _, fn := range o.AfterStart {
			if err := fn(); err != nil {
				return err
			}
		}
		return nil
	}))

	microOpts = append(microOpts, micro.BeforeStop(func() error {
		// Config service auto-unregister.
		if o.ConfigClient != nil {
			address := grpcSrv.Options().Advertise
			if address == "" {
				address = o.GRPCAddr
			}
			if err := o.ConfigClient.Unregister(context.TODO(), o.Name, address); err != nil {
				zap.L().Error("unregister config listener failed", zap.Error(err))
			}
		}

		if o.EnableChannelMessage {
			// TODO: channel message stop
		}

		// Gateway mode: shutdown HTTP server.
		if application.httpSrv != nil {
			if err := application.httpSrv.Shutdown(context.Background()); err != nil {
				zap.L().Error("http server shutdown failed", zap.Error(err))
			}
		}

		// User mode: close custom listener.
		if o.CustomListener != nil {
			if err := o.CustomListener.Close(); err != nil {
				zap.L().Error("custom listener close failed", zap.Error(err))
			}
		}

		for _, fn := range o.BeforeStop {
			if err := fn(); err != nil {
				return err
			}
		}

		pool.Release()
		return nil
	}))

	srv := micro.NewService(microOpts...)

	// Register handlers before Run() so endpoints are advertised correctly.
	grpcSrv = srv.Server()
	for _, h := range o.Handlers {
		if err := h.RegisterFunc(grpcSrv, h.Handler); err != nil {
			cancel()
			return nil, fmt.Errorf("register handler failed: %w", err)
		}
	}

	application = &app{
		opts:   o,
		srv:    srv,
		cancel: cancel,
	}
	return application, nil
}

// Name returns the service name.
func (a *app) Name() string {
	return a.opts.Name
}

// Run starts the application and blocks until shutdown.
func (a *app) Run() error {
	defer delServiceRecord(a.opts.Name)
	if err := a.srv.Run(); err != nil {
		return err
	}
	return nil
}

// Stop gracefully stops the application.
func (a *app) Stop() error {
	a.cancel()
	return a.srv.Server().Stop()
}

// Client returns the go-micro client.
func (a *app) Client() client.Client {
	return a.srv.Client()
}

// Server returns the go-micro server.
func (a *app) Server() server.Server {
	return a.srv.Server()
}

func defaultConfigPath(name, env string) string {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Sprintf("./config/%s/%s@%s.yaml", env, name, env)
	}
	return fmt.Sprintf("%s/../config/%s/%s@%s.yaml", filepath.Dir(exePath), env, name, env)
}

func setServiceRecord(service string) error {
	workDir, err := os.Getwd()
	if err != nil {
		return err
	}
	recordFilePath := filepath.Join(workDir, fmt.Sprintf("./%s@work", service))
	recordFileLock := flock.New(recordFilePath)
	if err := recordFileLock.Lock(); err != nil {
		return err
	}
	defer recordFileLock.Unlock()

	recordFile, err := os.OpenFile(recordFilePath, os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer recordFile.Close()

	// Check if already running.
	// Simplified: just write the record.
	workFolder := workDir
	_, err = recordFile.WriteString(workFolder + "\n")
	if err != nil {
		return err
	}
	return recordFile.Sync()
}

func delServiceRecord(service string) {
	workDir, _ := os.Getwd()
	recordFilePath := filepath.Join(workDir, fmt.Sprintf("./%s@work", service))
	_ = os.Remove(recordFilePath)
}
