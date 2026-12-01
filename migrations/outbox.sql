CREATE TABLE outbox (
 id BIGSERIAL PRIMARY KEY,
 source VARCHAR(100) NOT NULL,
 key VARCHAR(100) NOT NULL,
 value BIGINT NOT NULL,
 err VARCHAR(300),
 processed_date TIMESTAMP,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_outbox_pending ON outbox (source, key, processed_date);
