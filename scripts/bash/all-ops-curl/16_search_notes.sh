#!/bin/bash

# Search notes with full-text search
# Requires: JWT_TOKEN environment variable
# Usage: SEARCH_QUERY="test" ./16_search_notes.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

SEARCH_QUERY=${SEARCH_QUERY:-"test"}

curl -X GET "http://localhost:8080/notes?q=$SEARCH_QUERY" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json"

echo ""
