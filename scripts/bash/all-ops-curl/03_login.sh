#!/bin/bash

# Login and get JWT token
# This will export JWT_TOKEN environment variable for subsequent scripts

RESPONSE=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }')

echo "$RESPONSE"

# Extract token from response
JWT_TOKEN=$(echo "$RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -n "$JWT_TOKEN" ]; then
  echo ""
  echo "✓ Login successful!"
  echo "JWT_TOKEN=$JWT_TOKEN"
  echo ""
  echo "To use this token in other scripts, run:"
  echo "export JWT_TOKEN=\"$JWT_TOKEN\""
else
  echo ""
  echo "✗ Login failed or token not found in response"
fi
