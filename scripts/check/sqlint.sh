#!/usr/bin/env bash
# The check's sqlint step: sqlint holds the root module's statements and migrations to sqlint.toml,
# with GOWORK=off, writing nothing.
# See docs/stack.md
set -eu
cd "$(dirname "$0")/../.."
export GOWORK=off
echo "check: sqlint"
go tool sqlint
