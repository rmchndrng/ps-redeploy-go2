## build
go build -o /tmp/server.new .

## deploy
Atomic rename of the newly-built binary from /tmp/server.new to /app/server after the old process is stopped. The runtime manages the stop → swap → start sequence to ensure zero-downtime deploys.

## stop
pkill -TERM -f '/app/server'

## start
/app/server

## health
GET /health
