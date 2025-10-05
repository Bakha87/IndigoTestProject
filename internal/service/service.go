package service

import (
	"IndigoTestProject/config"
	"IndigoTestProject/internal/model"
	pg "IndigoTestProject/internal/repository"
	"context"
	"sync"
)

type Service interface {
	StartProducer(ctx context.Context)
	StartConsumers()
	CloseChannel()
	WaitConsumersDone()
	GetAggregations(ctx context.Context, req *model.AggregationsRequest) ([]*model.AggregationData, error)
}

type service struct {
	repository  pg.Repository
	config      *config.Configuration
	packetsChan chan *model.AggregationData
	wg          sync.WaitGroup
}

func New(repo pg.Repository, cfg *config.Configuration) Service {
	return &service{
		repository:  repo,
		config:      cfg,
		packetsChan: make(chan *model.AggregationData, 1),
	}
}
