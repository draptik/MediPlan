#!/bin/sh

# Start PostgreSQL with host networking
docker run -d --name mediplan-db --network=host \
  -e POSTGRES_USER=mediplan \
  -e POSTGRES_PASSWORD=mediplan \
  -e POSTGRES_DB=mediplan \
  postgres:17-alpine
