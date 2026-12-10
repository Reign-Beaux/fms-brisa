#!/bin/sh
set -eu

fail() {
    echo "10-check-backend-url: $1" >&2
    exit 1
}

url=${BACKEND_URL:-}
[ -n "$url" ] || fail 'BACKEND_URL is required'
case "$url" in
    */) fail 'BACKEND_URL must not end with /' ;;
esac
case "$url" in
    http://*) host=${url#http://} ;;
    https://*) host=${url#https://} ;;
    *) fail 'BACKEND_URL must start with http:// or https://' ;;
esac
case "$host" in
    */*) fail 'BACKEND_URL must not include a path' ;;
esac
