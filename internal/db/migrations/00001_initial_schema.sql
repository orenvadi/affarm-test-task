-- +goose Up
CREATE TABLE watched_currencies (
    coin_id VARCHAR(50) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE currency_prices (
    id BIGSERIAL PRIMARY KEY,
    coin_id VARCHAR(50) NOT NULL,
    price_usd NUMERIC(20, 10) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    CONSTRAINT fk_coin_id FOREIGN KEY (coin_id) REFERENCES watched_currencies(coin_id) ON DELETE CASCADE
);

CREATE INDEX idx_currency_prices_coin_id_timestamp ON currency_prices(coin_id, timestamp DESC);


-- +goose Down
DROP TABLE IF EXISTS currency_prices;
DROP TABLE IF EXISTS watched_currencies;
