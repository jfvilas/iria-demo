#!/usr/bin/env bash
#
# Builds the image of one demo application FROM ONE GIT TAG, and pushes it.
#
#   ./build.sh orders v1            tag orders-v1  ->  <registry>/iria-demo-orders:v1
#   ./build.sh orders v2 --no-push  build only
#
# The image is built from the tag's content (git archive), never from the working tree, and carries the
# OCI labels org.opencontainers.image.source / .revision with the commit of that tag. That commit is the
# one the demo pods are annotated with, so a diagnosis reads the source of exactly what runs.
#
# Registry: IRIA_DEMO_REGISTRY, docker.io/jfvilasoutlook by default.

set -euo pipefail

if [ $# -lt 2 ]; then
    echo "usage: $0 <app> <version> [--no-push]" >&2
    exit 1
fi

app=$1
version=$2
push=1
[ "${3:-}" = "--no-push" ] && push=0

tag="$app-$version"
registry=${IRIA_DEMO_REGISTRY:-docker.io/jfvilasoutlook}
source_url=https://github.com/jfvilas/iria-demo
image="$registry/iria-demo-$app:$version"

revision=$(git rev-parse "$tag^{commit}")

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git archive "$tag" "$app" | tar -x -C "$work"

docker build \
    --build-arg VERSION="$version" \
    --build-arg SOURCE="$source_url" \
    --build-arg REVISION="$revision" \
    -t "$image" "$work/$app"

if [ $push -eq 1 ]; then
    docker push "$image"
fi

echo "$image  revision $revision"
