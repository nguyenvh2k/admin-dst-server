#!/bin/bash
# start_api.sh

export API_KEY="dst@nguyen#2026@10001"
export AUTH_ENABLED=false
export GIN_MODE=release

API_BIN="./dst-api"
LOG_FILE="api.log"
PID_FILE="api.pid"

# Check if already running
if [ -f "$PID_FILE" ]; then
    OLD_PID=$(cat "$PID_FILE")
    if ps -p $OLD_PID > /dev/null 2>&1; then
        echo "API already running (PID: $OLD_PID)"
        exit 1
    fi
fi

# Start API
nohup $API_BIN > $LOG_FILE 2>&1 &
NEW_PID=$!

# Save PID
echo $NEW_PID > $PID_FILE

echo "✓ API started (PID: $NEW_PID)"
echo "Log file: $LOG_FILE"
echo ""
echo "Commands:"
echo "  View log:  tail -f $LOG_FILE"
echo "  Stop API:  kill $NEW_PID"
