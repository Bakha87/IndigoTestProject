package service

import (
	"IndigoTestProject/internal/model"
	"context"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

type mockRepo struct {
	saved []*model.AggregationData
}

func (m *mockRepo) Put(ctx context.Context, a *model.AggregationData) error {
	m.saved = append(m.saved, a)
	return nil
}

func (m *mockRepo) Get(ctx context.Context, req *model.AggregationsRequest) ([]*model.AggregationData, error) {
	return m.saved, nil
}

func TestStartConsumers(t *testing.T) {
	mock := &mockRepo{}
	s := &service{
		repository:  mock,
		packetsChan: make(chan *model.AggregationData, 20),
	}

	packets := []*model.AggregationData{
		{ID: uuid.New(), PacketDate: time.Now(), Values: []int{1, 3, 2}},
		{ID: uuid.New(), PacketDate: time.Now(), Values: []int{5, 2, 4}},
	}

	go s.StartConsumers()

	for _, p := range packets {
		s.packetsChan <- p
	}

	close(s.packetsChan)

	time.Sleep(time.Millisecond * 100)

	s.WaitConsumersDone()

	// Проверяем, что пакеты обработаны и максимальные значения верны
	require.Len(t, mock.saved, len(packets))
	require.Equal(t, 3, mock.saved[0].MaxValue)
	require.Equal(t, 5, mock.saved[1].MaxValue)
}
