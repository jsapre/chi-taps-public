#!/bin/bash

# Move notes to another folder
# Requires: JWT_TOKEN, NOTE_ID, and DEST_FOLDER_ID environment variables
# Usage: NOTE_ID=<note_id> DEST_FOLDER_ID=<folder_id> ./20_move_notes.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$NOTE_ID" ]; then
  echo "Error: NOTE_ID not set. Run 12_create_note.sh or export a note ID."
  exit 1
fi

if [ -z "$DEST_FOLDER_ID" ]; then
  echo "Error: DEST_FOLDER_ID not set. Export a destination folder ID."
  exit 1
fi

curl -X POST http://localhost:8080/notes/move \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"note_ids\": [\"$NOTE_ID\"],
    \"dest_folder_id\": \"$DEST_FOLDER_ID\"
  }"

echo ""
