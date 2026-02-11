#!/bin/sh
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
DOCKER_COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yml"

echo "Starting Docker testing environment..."
docker-compose -f "$DOCKER_COMPOSE_FILE" up -d --wait

cleanup() {
    echo "Cleaning up..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" down
}

# Register cleanup function to run on exit
trap cleanup EXIT

echo "Running tests..."
# Set connection string for tests
export PG_CONN_STR="postgres://postgres:password@localhost:5432/test"
go test -v ./...
