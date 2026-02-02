#!/bin/bash

# Delete a single note
# Requires: JWT_TOKEN and NOTE_ID environment variables

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$NOTE_ID" ]; then
  echo "Error: NOTE_ID not set. Run 12_create_note.sh or export a note ID."
  exit 1
fi

curl -X DELETE "http://localhost:8080/notes/$NOTE_ID" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json"

echo ""
echo "✓ Note deleted (if it existed)"
