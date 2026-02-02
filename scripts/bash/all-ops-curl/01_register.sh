#!/bin/bash

# Register a new user
# This is the first step - creates user "testuser" with password "password123"

curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "email": "testuser@example.com",
    "mobile": "1234567890",
    "dob": "1990-01-01",
    "human_token": "human-verified"
  }'

echo ""
echo "✓ User registered. Check logs/app.log for the OTP to verify email."
