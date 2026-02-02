#!/bin/bash

# Create a text note
# Requires: JWT_TOKEN and FOLDER_ID environment variables

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$FOLDER_ID" ]; then
  echo "Error: FOLDER_ID not set. Run 08_create_folder.sh or export a folder ID."
  exit 1
fi

RESPONSE=$(curl -s -X POST http://localhost:8080/notes \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"title\": \"My Test Note\",
    \"body_text\": \"This is the content of my test note. It can be encrypted.\",
    \"folder_id\": \"$FOLDER_ID\",
    \"is_binary\": false
  }")

echo "$RESPONSE"

# Extract note ID
NOTE_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -n "$NOTE_ID" ]; then
  echo ""
  echo "✓ Note created with ID: $NOTE_ID"
  echo "To use this note ID in other scripts, run:"
  echo "export NOTE_ID=\"$NOTE_ID\""
fi

echo ""
