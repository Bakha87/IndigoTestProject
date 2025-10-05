package repository

import (
	"IndigoTestProject/internal/model"
	"IndigoTestProject/pkg/database/postgres"
	"context"
)

type Repository interface {
	Put(ctx context.Context, req *model.AggregationData) error
	Get(ctx context.Context, req *model.AggregationsRequest) ([]*model.AggregationData, error)
}

type repository struct {
	pg *postgres.Postgres
}

func New(pg *postgres.Postgres) Repository {
	return &repository{pg: pg}
}
