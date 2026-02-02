#!/bin/bash

PORT=8080


echo "📊 Running wrk benchmark..."
wrk -t16 -c1000 -d10s "http://localhost:$PORT/inc"

echo "✅ Done."