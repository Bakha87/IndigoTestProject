package service

import "log/slog"

func (s *service) CloseChannel() {
	slog.Info("Closing channel...")
	close(s.packetsChan)
}
