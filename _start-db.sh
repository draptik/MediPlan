#!/bin/sh

# Start PostgreSQL with host networking
docker run -d --name mediplan-db --network=host \
  -e POSTGRES_USER=mediplan \
  -e POSTGRES_PASSWORD=mediplan \
  -e POSTGRES_DB=mediplan \
  docker.io/postgres:19-alpine@sha256:cac45fb483caee3668946088a1c0532db89d5285c28dbfeac889b4068296e06f
