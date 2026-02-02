#!/bin/bash

# Create a binary note (file upload)
# Requires: JWT_TOKEN and FOLDER_ID environment variables
# Usage: FILE_PATH=/path/to/file.pdf ./13_create_binary_note.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$FOLDER_ID" ]; then
  echo "Error: FOLDER_ID not set. Run 08_create_folder.sh or export a folder ID."
  exit 1
fi

# Create a test file if FILE_PATH not provided
if [ -z "$FILE_PATH" ]; then
  FILE_PATH="/tmp/test_upload.txt"
  echo "This is a test file for binary note upload" > "$FILE_PATH"
  echo "Using temporary file: $FILE_PATH"
fi

RESPONSE=$(curl -s -X POST http://localhost:8080/notes \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "title=Binary Test Note" \
  -F "folder_id=$FOLDER_ID" \
  -F "file=@$FILE_PATH")

echo "$RESPONSE"

# Extract note ID
NOTE_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -n "$NOTE_ID" ]; then
  echo ""
  echo "✓ Binary note created with ID: $NOTE_ID"
  echo "To use this note ID in other scripts, run:"
  echo "export NOTE_ID=\"$NOTE_ID\""
fi

echo ""
