#!/bin/bash

# Rename a folder
# Requires: JWT_TOKEN and FOLDER_ID environment variables
# Usage: FOLDER_ID=<folder_id> ./10_rename_folder.sh

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

if [ -z "$FOLDER_ID" ]; then
  echo "Error: FOLDER_ID not set. Run 08_create_folder.sh or export a folder ID."
  exit 1
fi

curl -X PATCH "http://localhost:8080/folders/$FOLDER_ID" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Renamed Folder"
  }'

echo ""
