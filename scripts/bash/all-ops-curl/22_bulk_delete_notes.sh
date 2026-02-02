#!/bin/bash

# Bulk delete multiple notes
# Requires: JWT_TOKEN environment variable
# Usage: NOTE_IDS='["id1","id2","id3"]' ./22_bulk_delete_notes.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

# Default to empty array if not provided
NOTE_IDS=${NOTE_IDS:-'[]'}

curl -X POST http://localhost:8080/notes/bulk-delete \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"note_ids\": $NOTE_IDS
  }"

echo ""
echo "Example usage:"
echo "NOTE_IDS='[\"note-id-1\",\"note-id-2\"]' ./22_bulk_delete_notes.sh"
