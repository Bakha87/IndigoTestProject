package service

import (
	"context"
	"log/slog"
	"time"
)

func (s *service) StartConsumers() {
	workerCount := 5
	s.wg.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			defer s.wg.Done()

			for packet := range s.packetsChan {

				maxVal := packet.Values[0]
				for _, v := range packet.Values {
					if v > maxVal {
						maxVal = v
					}
				}

				packet.MaxValue = maxVal

				err := s.repository.Put(context.Background(), packet)
				if err != nil {
					slog.Error("Failed to save packet",
						"id", packet.ID, slog.Time("packet_date", packet.PacketDate), "error", err)
				} else {
					slog.Info("Packet processed",
						"id", packet.ID, slog.Time("packet_date", packet.PacketDate), "max_value", maxVal, "worker_id", workerID)
				}

				time.Sleep(time.Second)
			}

			slog.Info("Worker stopped", "worker_id", workerID)
		}(i)
	}
}

func (s *service) WaitConsumersDone() {
	s.wg.Wait()
}
