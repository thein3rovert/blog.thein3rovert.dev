#!/usr/bin/env bash

# Automate deployment of blog.thein3rovert.dev (Go single-binary container).
set -e

ALLOWED_BRANCH="master"
CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD)

if [ "$CURRENT_BRANCH" != "$ALLOWED_BRANCH" ]; then
  echo "You are on the branch '$CURRENT_BRANCH'. Please switch to '$ALLOWED_BRANCH' before deploying."
  exit 1
fi

echo "Now on the correct branch: $CURRENT_BRANCH"
echo "Deployment starting..."

git pull origin "$ALLOWED_BRANCH"

read -p "Use sudo for Podman Compose? (y/N): " USE_SUDO
COMPOSE_CMD="podman compose"
if [[ "$USE_SUDO" == [yY] ]]; then
  COMPOSE_CMD="sudo $COMPOSE_CMD"
fi

echo "Using '$COMPOSE_CMD'"
echo "Stopping running application..."
$COMPOSE_CMD down

echo "Building and restarting application..."
$COMPOSE_CMD up --build -d

echo "Deployment completed successfully"
