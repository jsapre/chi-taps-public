#!/bin/bash

# Update user profile
# Requires: JWT_TOKEN environment variable

if [ -z "$JWT_TOKEN" ]; then
  echo "Error: JWT_TOKEN not set. Run 03_login.sh and export the token first."
  exit 1
fi

curl -X PATCH http://localhost:8080/profile \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Updated",
    "last_name": "Name",
    "email": "updated@example.com",
    "mobile": "9876543210",
    "dob": "1991-02-02"
  }'

echo ""
