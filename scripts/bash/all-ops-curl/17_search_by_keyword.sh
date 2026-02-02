#!/bin/bash

# Search notes by keyword (exact match in title)
# Requires: JWT_TOKEN environment variable
# Usage: KEYWORD="Test" ./17_search_by_keyword.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

KEYWORD=${KEYWORD:-"Test"}

curl -X GET "http://localhost:8080/notes?keyword=$KEYWORD" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json"

echo ""
