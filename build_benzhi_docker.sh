#!/bin/sh
set -eu
docker buildx build --platform linux/amd64,linux/arm64 -f benzhi.Dockerfile .
