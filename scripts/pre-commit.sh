#!/usr/bin/env bash

set -e

if ! type woke-detector > /dev/null; then
  echo "woke-detector is not installed, or is not available in your PATH."
  exit 1
fi

exec woke-detector "${@}" --exit-1-on-failure
