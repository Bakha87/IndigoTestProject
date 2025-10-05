package service

import (
	"IndigoTestProject/internal/model"
	"context"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestStartProducer(t *testing.T) {
	ch := make(chan *model.AggregationData, 10)

	srv := &service{
		packetsChan: ch,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	go srv.StartProducer(ctx)

	var packets []*model.AggregationData
	for {
		select {
		case p := <-ch:
			packets = append(packets, p)
		case <-ctx.Done():
			require.NotEmpty(t, packets, "Producer должен отправить хотя бы один пакет")
			for _, pkt := range packets {
				require.NotEqual(t, uuid.Nil, pkt.ID, "Packet ID не должен быть пустым")
				require.Len(t, pkt.Values, 100, "Values должно содержать 100 элементов")
			}
			return
		}
	}
}
