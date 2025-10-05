package repository

import (
	"IndigoTestProject/internal/model"
	"context"
	"fmt"
)

func (r *repository) Get(ctx context.Context, req *model.AggregationsRequest) ([]*model.AggregationData, error) {
	query := `
		SELECT packet_id, packet_date, max_value
		FROM public.aggregation_data
		WHERE packet_id = $1
		  AND packet_date BETWEEN $2 AND $3
	`

	rows, err := r.pg.Pool.Query(ctx, query, req.PacketID, req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("failed to query aggregation_data: %w", err)
	}
	defer rows.Close()

	var result []*model.AggregationData
	for rows.Next() {
		var agg model.AggregationData
		if err := rows.Scan(&agg.ID, &agg.PacketDate, &agg.MaxValue); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		result = append(result, &agg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return result, nil
}
