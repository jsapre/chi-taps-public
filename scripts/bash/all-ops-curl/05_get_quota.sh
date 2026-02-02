#!/bin/bash

# Get storage quota usage
# Requires: JWT_TOKEN environment variable

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

curl -X GET http://localhost:8080/profile/quota \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json"

echo ""
