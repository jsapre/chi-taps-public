#!/bin/bash

# Download a binary note
# Requires: JWT_TOKEN and NOTE_ID environment variables
# Usage: OUTPUT_FILE=/path/to/save.pdf ./19_download_note.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$NOTE_ID" ]; then
  echo "Error: NOTE_ID not set. Run 13_create_binary_note.sh or export a note ID."
  exit 1
fi

OUTPUT_FILE=${OUTPUT_FILE:-"/tmp/downloaded_note"}

curl -X GET "http://localhost:8080/notes/$NOTE_ID/download" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -o "$OUTPUT_FILE"

echo ""
echo "✓ Note downloaded to: $OUTPUT_FILE"
