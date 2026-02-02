#!/bin/bash

# Update password
# Requires: JWT_TOKEN environment variable

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

curl -X POST http://localhost:8080/password \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "password123",
    "new_password": "newpassword456"
  }'

echo ""
echo "Note: If successful, you'll need to login again with the new password"
