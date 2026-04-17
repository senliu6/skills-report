#!/usr/bin/env bash
set -e

PORT=${PORT:-8081}
FRONTEND_PORT=${FRONTEND_PORT:-5173}

kill_port() {
  local port=$1
  local pids
  pids=$(lsof -ti tcp:"$port" 2>/dev/null || true)
  if [ -n "$pids" ]; then
    echo "Killing process(es) on port $port: $pids"
    echo "$pids" | xargs kill -9 2>/dev/null || true
    sleep 0.5
  fi
}

kill_port "$PORT"
kill_port "$FRONTEND_PORT"

cleanup() {
  echo ""
  echo "Shutting down..."
  kill "$GO_PID" "$VITE_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# Start Go API
echo "Starting Go API on port $PORT..."
go run . serve --port "$PORT" &
GO_PID=$!

# Start Vite dev server
echo "Starting Vite dev server on port $FRONTEND_PORT..."
(cd web && npm run dev -- --port "$FRONTEND_PORT") &
VITE_PID=$!

echo ""
echo "✓ API:      http://localhost:$PORT"
echo "✓ Frontend: http://localhost:$FRONTEND_PORT  (hot reload)"
echo "  Press Ctrl+C to stop."
echo ""

wait
