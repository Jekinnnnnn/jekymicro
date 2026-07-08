package rank

import (
	"context"
	"errors"
	"fmt"

	"github.com/asim/go-micro/v3/client"
	"github.com/asim/go-micro/v3/server"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/pool"
	rankcodec "github.com/jekymicro/jekymicro/rank/internal/codec"
	rankconst "github.com/jekymicro/jekymicro/rank/internal/rankconst"
	"github.com/jekymicro/jekymicro/rank/internal/dispatch"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	"go.uber.org/zap"
)

// ErrUnknownQueryType is returned when a query type has no registered handler.
var ErrUnknownQueryType = errors.New("rank: unknown query type")

// RankService implements the gRPC DB service handlers for rank queries.
type RankService struct {
	asyncErrorHandler func(context.Context, *db.QueryRequest, error)
	handlers          map[uint32]func([]byte) ([]byte, error)
}

// ServiceOption configures a RankService.
type ServiceOption func(*RankService)

// WithAsyncErrorHandler sets a callback that receives errors from async handlers.
// The callback is invoked on the goroutine pool worker, not the caller goroutine.
func WithAsyncErrorHandler(h func(context.Context, *db.QueryRequest, error)) ServiceOption {
	return func(s *RankService) {
		s.asyncErrorHandler = h
	}
}

// NewRankService creates a RankService with the given options.
func NewRankService(opts ...ServiceOption) *RankService {
	svc := &RankService{
		handlers: make(map[uint32]func([]byte) ([]byte, error)),
	}
	for _, opt := range opts {
		opt(svc)
	}
	svc.initHandlers()
	return svc
}

func (s *RankService) initHandlers() {
	s.handlers[rankconst.QueryTypeRankList] = s.handleRankList
	s.handlers[rankconst.QueryTypeGetMyRank] = s.handleGetMyRank
	s.handlers[rankconst.QueryTypeStatus] = s.handleStatus
	s.handlers[rankconst.QueryTypeAddScore] = s.handleAddScore
	s.handlers[rankconst.QueryTypeSetScore] = s.handleSetScore
	s.handlers[rankconst.QueryTypeSetScoreWhenHigher] = s.handleSetScoreWhenHigher
	s.handlers[rankconst.QueryTypeSetScoreWhenHigherWithTime] = s.handleSetScoreWhenHigherWithTime
}

// BlockQuery executes a synchronous rank query.
func (s *RankService) BlockQuery(ctx context.Context, req *db.QueryRequest, resp *db.QueryResponse) error {
	h, ok := s.handlers[req.Type]
	if !ok {
		return fmt.Errorf("%w: %d", ErrUnknownQueryType, req.Type)
	}
	result, err := h(req.Args)
	resp.Result = result
	return err
}

// AsyncQuery executes an asynchronous rank query via the global goroutine pool.
// It returns an error only if the task cannot be submitted to the pool. Handler
// errors are logged; if WithAsyncErrorHandler was configured, the callback is
// invoked with the error and the original request.
func (s *RankService) AsyncQuery(ctx context.Context, req *db.QueryRequest, resp *db.NilResponse) error {
	h, ok := s.handlers[req.Type]
	if !ok {
		return fmt.Errorf("%w: %d", ErrUnknownQueryType, req.Type)
	}
	return pool.Submit(func() {
		if _, err := h(req.Args); err != nil {
			zap.L().Error("AsyncQuery handler error",
				zap.Uint32("type", req.Type),
				zap.Error(err),
			)
			if s.asyncErrorHandler != nil {
				s.asyncErrorHandler(ctx, req, err)
			}
		}
	})
}

// RegisterRankService registers the RankService onto a go-micro server.
// The signature matches jekymicro's WithHandler registration contract.
func RegisterRankService(srv interface{}, handler interface{}) error {
	msrv, ok := srv.(server.Server)
	if !ok {
		return fmt.Errorf("RegisterRankService: expected server.Server, got %T", srv)
	}
	return msrv.Handle(server.NewHandler(handler))
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

func (s *RankService) handleRankList(args []byte) ([]byte, error) {
	var req rankmodel.RankListReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeRankList, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.RankListResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for ranklist")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleGetMyRank(args []byte) ([]byte, error) {
	var req rankmodel.GetMyRankReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeGetMyRank, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.GetMyRankResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for getmyrank")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleStatus(args []byte) ([]byte, error) {
	var req rankmodel.StatusReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeStatus, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.StatusResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for status")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleAddScore(args []byte) ([]byte, error) {
	var req rankmodel.ScoreReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeAddScore, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.ScoreResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for addscore")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleSetScore(args []byte) ([]byte, error) {
	var req rankmodel.ScoreReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeSetScore, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.ScoreResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for setscore")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleSetScoreWhenHigher(args []byte) ([]byte, error) {
	var req rankmodel.ScoreReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeSetScoreWhenHigher, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.ScoreResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for setscorewhenhigher")
	}
	return rankcodec.Marshal(resp)
}

func (s *RankService) handleSetScoreWhenHigherWithTime(args []byte) ([]byte, error) {
	var req rankmodel.ScoreReq
	if err := rankcodec.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, err := dispatch.QueryRank(req.RankID, req.RankConfigID, rankconst.MsgTypeSetScoreWhenHigherWithTime, req)
	if err != nil {
		return nil, err
	}
	resp, ok := result.(rankmodel.ScoreResp)
	if !ok {
		return nil, fmt.Errorf("unexpected response type for setscorewhenhigherwithtime")
	}
	return rankcodec.Marshal(resp)
}

// ---------------------------------------------------------------------------
// RankClient
// ---------------------------------------------------------------------------

// RankClient wraps a go-micro client for calling the rank service.
type RankClient struct {
	client      client.Client
	serviceName string
}

// NewRankClient creates a RankClient from a go-micro client and service name.
func NewRankClient(c client.Client, serviceName string) *RankClient {
	return &RankClient{
		client:      c,
		serviceName: serviceName,
	}
}

func (c *RankClient) blockQuery(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	req := c.client.NewRequest(c.serviceName, "RankService.BlockQuery", &db.QueryRequest{
		Type: queryType,
		Args: args,
	})
	resp := &db.QueryResponse{}
	if err := c.client.Call(ctx, req, resp, opts...); err != nil {
		return nil, err
	}
	return resp.Result, nil
}

// RankList queries the rank list.
func (c *RankClient) RankList(ctx context.Context, req rankmodel.RankListReq, opts ...client.CallOption) (*rankmodel.RankListResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeRankList, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.RankListResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyRank queries the user's own rank.
func (c *RankClient) GetMyRank(ctx context.Context, req rankmodel.GetMyRankReq, opts ...client.CallOption) (*rankmodel.GetMyRankResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeGetMyRank, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.GetMyRankResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Status queries the rank status.
func (c *RankClient) Status(ctx context.Context, req rankmodel.StatusReq, opts ...client.CallOption) (*rankmodel.StatusResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeStatus, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.StatusResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AddScore adds score to a user.
func (c *RankClient) AddScore(ctx context.Context, req rankmodel.ScoreReq, opts ...client.CallOption) (*rankmodel.ScoreResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeAddScore, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.ScoreResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetScore sets the user's score.
func (c *RankClient) SetScore(ctx context.Context, req rankmodel.ScoreReq, opts ...client.CallOption) (*rankmodel.ScoreResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeSetScore, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.ScoreResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetScoreWhenHigher sets the user's score only if the new score is higher.
func (c *RankClient) SetScoreWhenHigher(ctx context.Context, req rankmodel.ScoreReq, opts ...client.CallOption) (*rankmodel.ScoreResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeSetScoreWhenHigher, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.ScoreResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetScoreWhenHigherWithTime sets the user's score only if the new score is higher, with time tie-breaker.
func (c *RankClient) SetScoreWhenHigherWithTime(ctx context.Context, req rankmodel.ScoreReq, opts ...client.CallOption) (*rankmodel.ScoreResp, error) {
	args, err := rankcodec.Marshal(req)
	if err != nil {
		return nil, err
	}
	result, err := c.blockQuery(ctx, rankconst.QueryTypeSetScoreWhenHigherWithTime, args, opts...)
	if err != nil {
		return nil, err
	}
	var resp rankmodel.ScoreResp
	if err := rankcodec.Unmarshal(result, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
