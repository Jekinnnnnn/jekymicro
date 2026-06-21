package db

import (
	"bytes"
	"context"
	"fmt"

	"github.com/asim/go-micro/v3/client"
	"github.com/asim/go-micro/v3/server"
	"github.com/jekymicro/jekymicro/db/store"
)

// QueryRequest is the request payload for BlockQuery / AsyncQuery.
// It mirrors the cattie proto but uses plain Go structs (proto-agnostic).
type QueryRequest struct {
	Type uint32 `json:"type"`
	Args []byte `json:"args"`
}

// QueryResponse is the response payload for BlockQuery.
type QueryResponse struct {
	Result []byte `json:"result"`
}

// NilResponse is the response payload for AsyncQuery (fire-and-forget).
type NilResponse struct{}

// DBService implements the gRPC DB service handlers.
type DBService struct {
	router QueryRouter
}

// NewDBService creates a DBService backed by the given QueryRouter.
func NewDBService(router QueryRouter) *DBService {
	return &DBService{router: router}
}

// BlockQuery executes a synchronous query via the router.
func (s *DBService) BlockQuery(ctx context.Context, req *QueryRequest, resp *QueryResponse) error {
	result, err := s.router.BlockQuery(req.Type, req.Args)
	resp.Result = result
	return err
}

// AsyncQuery executes an asynchronous query via the router.
func (s *DBService) AsyncQuery(ctx context.Context, req *QueryRequest, resp *NilResponse) error {
	return s.router.AsyncQuery(req.Type, req.Args)
}

// RegisterDBService registers the DBService onto a go-micro server.
func RegisterDBService(srv server.Server, router QueryRouter) error {
	handler := server.NewHandler(NewDBService(router))
	return srv.Handle(handler)
}

// ---------------------------------------------------------------------------
// Client-side helpers
// ---------------------------------------------------------------------------

// DBClient wraps a go-micro client for calling the DB service.
type DBClient struct {
	client client.Client
}

// NewDBClient creates a DBClient from a go-micro client.
func NewDBClient(c client.Client) *DBClient {
	return &DBClient{client: c}
}

// BlockQuery calls the DB service synchronously. Optional call options can be
// used for direct addressing (e.g. client.WithAddress) when no registry is set up.
func (c *DBClient) BlockQuery(ctx context.Context, serviceName string, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	req := c.client.NewRequest(serviceName, "DBService.BlockQuery", &QueryRequest{
		Type: queryType,
		Args: args,
	})
	resp := &QueryResponse{}
	if err := c.client.Call(ctx, req, resp, opts...); err != nil {
		return nil, fmt.Errorf("dbclient BlockQuery failed: %w", err)
	}
	return resp.Result, nil
}

// Query is an alias for BlockQuery so *DBClient satisfies interfaces that
// expect a Query method.
func (c *DBClient) Query(ctx context.Context, serviceName string, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	return c.BlockQuery(ctx, serviceName, queryType, args, opts...)
}

// AsyncQuery calls the DB service asynchronously (fire-and-forget).
func (c *DBClient) AsyncQuery(ctx context.Context, serviceName string, queryType uint32, args []byte, opts ...client.CallOption) error {
	req := c.client.NewRequest(serviceName, "DBService.AsyncQuery", &QueryRequest{
		Type: queryType,
		Args: args,
	})
	resp := &NilResponse{}
	return c.client.Call(ctx, req, resp, opts...)
}

// ---------------------------------------------------------------------------
// FileStore-backed router helper
// ---------------------------------------------------------------------------

const (
	// QueryTypeLoad loads a value by key from the file store.
	QueryTypeLoad = 1
	// QueryTypeSave saves a key-value pair to the file store.
	QueryTypeSave = 2
	// QueryTypeDelete removes a key from the file store.
	QueryTypeDelete = 3
)

// NewFileStoreRouter creates a FileStore-backed QueryRouter with default
// load/save/delete query handlers. This is a convenience helper for quickly
// standing up a file-based DB service without manually wiring handlers.
//
// Usage:
//
//	fs, router, err := db.NewFileStoreRouter("./db_data")
//	defer fs.Close()
//	app, err := jekymicro.New("my-db", jekymicro.WithDBService(router))
func NewFileStoreRouter(dataDir string) (*store.FileStore, QueryRouter, error) {
	fs, err := store.NewFileStore(dataDir)
	if err != nil {
		return nil, nil, fmt.Errorf("db: init filestore failed: %w", err)
	}

	router := NewDefaultRouter()

	// Load: args = key ([]byte)
	router.Register(QueryTypeLoad, func(args []byte) ([]byte, error) {
		return fs.Get(string(args))
	})

	// Save: args = key\nvalue
	router.Register(QueryTypeSave, func(args []byte) ([]byte, error) {
		parts := bytes.SplitN(args, []byte("\n"), 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("db: save args must be key\\nvalue")
		}
		return nil, fs.Set(string(parts[0]), parts[1])
	})

	// Delete: args = key ([]byte)
	router.Register(QueryTypeDelete, func(args []byte) ([]byte, error) {
		return nil, fs.Delete(string(args))
	})

	return fs, router, nil
}
