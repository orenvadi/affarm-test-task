-- name: AddWatchedCurrency :one
INSERT INTO watched_currencies (coin_id)
VALUES ($1)
RETURNING *;

-- name: GetWatchedCurrency :one
SELECT * FROM watched_currencies
WHERE coin_id = $1;

-- name: ListWatchedCurrencies :many
SELECT * FROM watched_currencies;

-- name: RemoveWatchedCurrency :exec
DELETE FROM watched_currencies
WHERE coin_id = $1;

-- name: RecordPrice :one
INSERT INTO currency_prices (coin_id, price_usd, timestamp)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetPriceAtTimestamp :one
-- Find the price at the closest timestamp to the requested one.
-- It calculates the absolute difference between the stored timestamp and the target timestamp
-- and orders by that difference to find the nearest one.
SELECT * FROM currency_prices
WHERE coin_id = $1
ORDER BY abs(extract(epoch from timestamp) - extract(epoch from $2::timestamptz))
LIMIT 1;
