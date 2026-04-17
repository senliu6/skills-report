#!/usr/bin/env bash
set -e

PORT=${PORT:-8081}
FRONTEND_PORT=${FRONTEND_PORT:-5173}

# ── Kill anything on the ports we need ──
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

# ── Build frontend ──
echo "Building frontend..."
(cd web && npm run build)

# ── Start Go server in background ──
echo "Starting Go server on port $PORT..."
go run . serve --port "$PORT" &
GO_PID=$!

# ── Trap to clean up on exit ──
cleanup() {
  echo ""
  echo "Shutting down..."
  kill "$GO_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

echo ""
echo "✓ Serving at http://localhost:$PORT"
echo "  Press Ctrl+C to stop."
echo ""

wait "$GO_PID"
