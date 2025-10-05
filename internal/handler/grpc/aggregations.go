package grpc

import (
	"IndigoTestProject/internal/model"
	"IndigoTestProject/internal/proto"
	"context"
	"fmt"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log/slog"
)

func (h *Handler) GetAggregations(ctx context.Context, req *proto.GetAggregationsRequest) (*proto.GetAggregationsResponse, error) {
	var modelReq model.AggregationsRequest

	if req.Id == "" {
		return nil, fmt.Errorf("id is required")
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid id format")
	}
	modelReq.PacketID = id

	if req.From == nil || req.To == nil {
		return nil, fmt.Errorf("both 'from' and 'to' timestamps are required")
	}
	modelReq.From = req.From.AsTime()
	modelReq.To = req.To.AsTime()

	results, err := h.srv.GetAggregations(ctx, &modelReq)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get aggregations", "error", err)
		return nil, fmt.Errorf("failed to get aggregations: %w", err)
	}

	resp := &proto.GetAggregationsResponse{}
	for _, d := range results {
		resp.Data = append(resp.Data, &proto.AggregationData{
			Id:         d.ID.String(),
			PacketDate: timestamppb.New(d.PacketDate),
			MaxValue:   int32(d.MaxValue),
		})
	}

	return resp, nil

}
