package repository

import (
	"IndigoTestProject/internal/model"
	"context"
	"fmt"
)

func (r *repository) Put(ctx context.Context, req *model.AggregationData) error {
	query := `INSERT INTO public.aggregation_data(packet_id, packet_date, max_value) VALUES ($1, $2, $3)`

	_, err := r.pg.Pool.Exec(ctx, query, req.ID, req.PacketDate, req.MaxValue)
	if err != nil {
		return fmt.Errorf("unable to insert row: %w", err)
	}

	return nil
}
