# Crypto Price Tracker Microservice

A microservice built with Go that collects, stores, and displays the values of cryptocurrencies. It uses PostgreSQL for storage, `sqlc` for type-safe database access, `goose` for migrations, and is packaged with Docker Compose.

## Features

-   Add/Remove cryptocurrencies to a watchlist.
-   Automatically fetches and stores the price of watched currencies at a configurable interval.
-   API endpoint to retrieve the price of a currency at a specific timestamp (or the closest available one).
-   API Documentation via Swagger.

## Tech Stack

-   **Language**: Go 1.24
-   **Database**: PostgreSQL
-   **DB Migrations**: `goose`
-   **ORM/Query Builder**: `sqlc`
-   **Server**: Go Standard Library (`net/http`)
-   **Containerization**: Docker & Docker Compose
-   **API Documentation**: Swagger (`swaggo`)

## Prerequisites

-   Docker
-   Docker Compose

## Getting Started

### 1. Configuration

Copy the example environment file and customize it if needed. The default values are set up to work with the `docker-compose.yml` file.

```bash
cp .env.example .env
```

The `TRACKER_INTERVAL_SECONDS` in the `.env` file controls how often (in seconds) the service fetches prices for watched currencies.

### 2. Build and Run

Use Docker Compose to build the Go application image and start the `api` and `db` services.

```bash
docker-compose up --build
```

The application will be running and accessible on `http://localhost:8080`.

The first time you run this, Docker will download the necessary base images and build the Go application. The `docker-entrypoint.sh` script inside the `api` container will automatically wait for the database to be ready and then apply the necessary database migrations using `goose`.

### 3. API Documentation

Once the service is running, you can access the interactive Swagger API documentation at:

**[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

## API Endpoints

All requests and responses are in JSON format.

### Add a cryptocurrency to watchlist

Adds a coin to the watchlist and begins fetching its price periodically. Use the coin ID from CoinGecko (e.g., `bitcoin`, `ethereum`, `dogecoin`).

-   **URL**: `/currency/add`
-   **Method**: `POST`
-   **Body**:
    ```json
    {
      "coin": "bitcoin"
    }
    ```
-   **Example with `curl`**:
    ```bash
    curl -X POST http://localhost:8080/currency/add \
    -H "Content-Type: application/json" \
    -d '{"coin": "bitcoin"}'
    ```

### Remove a cryptocurrency from watchlist

Removes a coin from the watchlist and stops fetching its price.

-   **URL**: `/currency/remove`
-   **Method**: `POST`
-   **Body**:
    ```json
    {
      "coin": "bitcoin"
    }
    ```
-   **Example with `curl`**:
    ```bash
    curl -X POST http://localhost:8080/currency/remove \
    -H "Content-Type: application/json" \
    -d '{"coin": "bitcoin"}'
    ```

### Get the price of a cryptocurrency

Retrieves the recorded price of a currency from the local database at a specific point in time. The `timestamp` should be a Unix timestamp. The service returns the price at the closest available timestamp if an exact match is not found.

-   **URL**: `/currency/price`
-   **Method**: `POST`
-   **Body**:
    ```json
    {
      "coin": "bitcoin",
      "timestamp": 1736500490
    }
    ```
-   **Example with `curl`**:
    ```bash
    # Note: You need to add a currency and wait for a price to be recorded first.
    # The timestamp below is an example. Use a recent timestamp.
    curl -X POST http://localhost:8080/currency/price \
    -H "Content-Type: application/json" \
    -d '{"coin": "bitcoin", "timestamp": 1672531200}'
    ```

## Project Structure

The project follows a standard Go project layout to separate concerns:

-   `cmd/api/main.go`: Application entry point.
-   `internal/`: Contains all the private application logic.
    -   `api/`: HTTP handlers, router, and request/response models.
    -   `client/`: Client for external APIs (CoinGecko).
    -   `config/`: Configuration loading.
    -   `database/`: Database connection logic.
    -   `db/`: `sqlc` configuration, SQL queries, and Goose migrations.
    -   `tracker/`: The core price tracking logic.
-   `docker-compose.yml`: Defines the services, networks, and volumes.
-   `Dockerfile`: Defines the multi-stage build for the Go application.
