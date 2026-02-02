#!/bin/bash

# Create a folder
# Requires: JWT_TOKEN environment variable

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

RESPONSE=$(curl -s -X POST http://localhost:8080/folders \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Test Folder"
  }')

echo "$RESPONSE"

# Extract folder ID
FOLDER_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -n "$FOLDER_ID" ]; then
  echo ""
  echo "✓ Folder created with ID: $FOLDER_ID"
  echo "To use this folder ID in other scripts, run:"
  echo "export FOLDER_ID=\"$FOLDER_ID\""
fi

echo ""
