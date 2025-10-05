package grpc

import (
	"IndigoTestProject/internal/proto"
	"IndigoTestProject/internal/service"
)

type Handler struct {
	srv service.Service
	proto.UnimplementedAggregationServiceServer
}

func New(srv service.Service) *Handler {
	return &Handler{
		srv: srv,
	}
}
