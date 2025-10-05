package model

import (
	"github.com/google/uuid"
	"time"
)

type AggregationData struct {
	ID         uuid.UUID `json:"id"`
	PacketDate time.Time `json:"packet_date"`
	Values     []int     `json:"values,omitempty"`
	MaxValue   int       `json:"max_value"`
}

type AggregationsRequest struct {
	PacketID uuid.UUID `json:"id"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
}
