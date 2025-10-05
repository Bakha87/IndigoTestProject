package service

import (
	"IndigoTestProject/internal/model"
	"context"
)

func (s *service) GetAggregations(ctx context.Context, req *model.AggregationsRequest) ([]*model.AggregationData, error) {
	return s.repository.Get(ctx, req)
}
