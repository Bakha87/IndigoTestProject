CREATE TABLE IF NOT EXISTS public.aggregation_data (
    id           SERIAL PRIMARY KEY,
    packet_id    UUID NOT NULL UNIQUE,
    packet_date  TIMESTAMP WITH TIME ZONE NOT NULL,
    max_value    INT NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE UNIQUE INDEX idx_aggregation_data_packet_id
    ON aggregation_data (packet_id);

CREATE INDEX idx_aggregation_data_packet_date
    ON aggregation_data (packet_date DESC);