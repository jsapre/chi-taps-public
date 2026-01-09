#!/bin/bash
set -e
BASE_URL="http://localhost:8080"
USERNAME="curl_$(date +%s)"
PASSWORD="pass"
echo "1. Registering user $USERNAME..."
curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\",\"first_name\":\"Curl\",\"last_name\":\"Tester\",\"email\":\"$USERNAME@test.com\",\"mobile\":\"1234567890\"}" > /dev/null
echo "2. Logging in..."
TOKEN=$(curl -s -X POST "$BASE_URL/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" | jq -r '.token')
if [ "$TOKEN" == "null" ]; then
  echo "Login failed"
  exit 1
fi
echo "Token received."
echo "3. Creating Folder..."
# Folders API requires name
FOLDER_ID=$(curl -s -X POST "$BASE_URL/folders" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Curl Folder\"}" | jq -r '.id')
echo "Folder created: $FOLDER_ID"
echo "4. Creating Note..."
# Create note (returns note object)
NOTE_RES=$(curl -s -X POST "$BASE_URL/notes" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"New Curl Note\",\"folder_id\":\"$FOLDER_ID\",\"body_text\":\"\"}")
NOTE_ID=$(echo $NOTE_RES | jq -r '.id')
echo "Note created: $NOTE_ID"
echo "5. Updating Note with unique body..."
UNIQUE_BODY="uniquebody_$(date +%s)"
curl -s -X PATCH "$BASE_URL/notes/$NOTE_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"Updated Curl Note\",\"body_text\":\"$UNIQUE_BODY\",\"keywords\":\"curlkey\"}" > /dev/null
echo "Note updated with body: $UNIQUE_BODY"
echo "6. Searching for unique body..."
SEARCH_RES=$(curl -s -X GET "$BASE_URL/notes?q=$UNIQUE_BODY" \
  -H "Authorization: Bearer $TOKEN")
# Count results
COUNT=$(echo $SEARCH_RES | jq '. | length')
echo "Search results count: $COUNT"
if [ "$COUNT" -gt 0 ]; then
  echo "SUCCESS: Note found via search!"
  echo $SEARCH_RES | jq .
else
  echo "FAILURE: Note NOT found via search."
  exit 1
fi