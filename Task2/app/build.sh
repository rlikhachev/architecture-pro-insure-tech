#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"
ARCH=${1:-arm64}
CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -o scaletestapp .
docker build -t ghcr.io/yandex-practicum/scaletestapp:latest .
docker save ghcr.io/yandex-practicum/scaletestapp:latest -o /tmp/scaletestapp-local.tar
eval "$(minikube docker-env)"
docker load -i /tmp/scaletestapp-local.tar
echo "image ready in minikube: ghcr.io/yandex-practicum/scaletestapp:latest (linux/$ARCH)"
