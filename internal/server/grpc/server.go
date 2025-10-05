package grpc

import (
	grpcHandler "IndigoTestProject/internal/handler/grpc"
	"IndigoTestProject/internal/proto"
	"google.golang.org/grpc"
	"log"
	"log/slog"
	"net"
)

type Server struct {
	address     string
	grpcHandler *grpcHandler.Handler
}

func New(gh *grpcHandler.Handler, addr string) *Server {
	return &Server{
		grpcHandler: gh,
		address:     addr,
	}
}

func (s *Server) Run() {
	slog.Info("Starting gRPC server...", "address", s.address)

	srv := grpc.NewServer()

	proto.RegisterAggregationServiceServer(srv, s.grpcHandler)

	lis, err := net.Listen("tcp", s.address)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", s.address, err)
	}

	if err := srv.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
