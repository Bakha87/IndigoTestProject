package service

import (
	"IndigoTestProject/internal/model"
	"IndigoTestProject/internal/utils"
	"context"
	"github.com/google/uuid"
	"log/slog"
	"time"
)

func (s *service) StartProducer(ctx context.Context) {
	slog.Info("Producer started...")
	for {
		select {
		case <-ctx.Done():
			slog.Info("Producer stopped")
			return
		default:
			a := &model.AggregationData{
				ID:         uuid.New(),
				PacketDate: time.Now(),
				Values:     utils.GenerateValues(100),
			}

			select {
			case s.packetsChan <- a:
				slog.Info("Producer sent", "id", a.ID, "values", a.Values)
			case <-ctx.Done():
				return
			}
		}
	}
}
