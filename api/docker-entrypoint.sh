#!/bin/sh
set -e
mkdir -p /data/uploads
chown -R keido:keido /data
exec su-exec keido "$@"
