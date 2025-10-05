package server

import (
	"fmt"
)

func Endpoint(s *Server, version string) {
	ver := fmt.Sprintf("/api/%s", version)

	v := s.srv.Group(ver)

	v.GET("/aggregations", s.handler.GetAggregations)
}
