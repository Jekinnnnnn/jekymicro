//go:build ignore

// Package main provides an example showing how a User service handler can forward
// a protocol.Base request to the Rank service and send the response back to the client.
//
// This file is excluded from normal builds via //go:build ignore so it does not
// break go test ./... in the rank module (it imports User service packages that
// may not be needed by the main rank module).
package main

import (
	"context"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/rank"
	rankcodec "github.com/jekymicro/jekymicro/rank/internal/codec"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/registry"
)

// RegisterRankForwarders registers server->server handlers on the User service
// Registry that forward incoming protocol messages to the Rank service via
// rankClient and send the response back to the client session.
func RegisterRankForwarders(reg *registry.Registry, rankClient *rank.RankClient) {
	// Example: msgId 2001 forwards a RankList request to the Rank service.
	reg.RegisterSS(2001, func(agent interfaces.Session, base *protocol.Base) error {
		ctx := context.Background()

		// 1. Unmarshal the incoming request buffer into RankListReq.
		var req rankmodel.RankListReq
		if err := rankcodec.Unmarshal(base.Buffer, &req); err != nil {
			// On unmarshal error, send back an error response preserving MsgId and Seq.
			return agent.Send(ctx, &protocol.Base{
				MsgId:   base.MsgId,
				Seq:     base.Seq,
				ErrCode: 1, // non-zero error code indicates failure
			})
		}

		// 2. Call the Rank service.
		resp, err := rankClient.RankList(ctx, req)
		if err != nil {
			// On RPC error, send back an error response preserving MsgId and Seq.
			return agent.Send(ctx, &protocol.Base{
				MsgId:   base.MsgId,
				Seq:     base.Seq,
				ErrCode: 2, // non-zero error code indicates RPC failure
			})
		}

		// 3. Marshal the successful response.
		data, err := rankcodec.Marshal(resp)
		if err != nil {
			// On marshal error, send back an error response preserving MsgId and Seq.
			return agent.Send(ctx, &protocol.Base{
				MsgId:   base.MsgId,
				Seq:     base.Seq,
				ErrCode: 3, // non-zero error code indicates marshal failure
			})
		}

		// 4. Send the successful response back to the client with original MsgId and Seq.
		return agent.Send(ctx, &protocol.Base{
			MsgId:  base.MsgId,
			Seq:    base.Seq,
			Buffer: data,
		})
	})
}
