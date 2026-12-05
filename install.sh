#!/bin/sh
set -eu

bin="$(pwd)/godis-cli"
if [ ! -f "$bin" ]; then
	echo "build first: go build -o godis-cli ." >&2
	exit 1
fi

ln -sf "$bin" /usr/local/bin/godis-cli
echo "installed /usr/local/bin/godis-cli -> $bin"
