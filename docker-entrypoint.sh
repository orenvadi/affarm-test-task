#!/bin/sh
set -e

echo "Waiting for postgres..."
while ! nc -z db 5432; do
  sleep 1
done
echo "PostgreSQL started"

echo "Running database migrations..."
goose -dir /migrations up

echo "Starting the application..."
exec /crypto-tracker
