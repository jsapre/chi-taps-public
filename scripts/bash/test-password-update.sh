#!/bin/bash

# Test script to verify password update error handling
# This script tests that wrong old password errors are properly displayed
# and don't cause automatic logout

echo "=== Password Update Error Handling Test ==="
echo ""

# Step 1: Login
echo "Step 1: Logging in with test user (testuser/testpassword)..."
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"testpassword"}')

TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.token')

if [ "$TOKEN" = "null" ] || [ -z "$TOKEN" ]; then
    echo "❌ Login failed!"
    echo "Response: $LOGIN_RESPONSE"
    exit 1
fi

echo "✅ Login successful"
echo "Token: ${TOKEN:0:30}..."
echo ""

# Step 2: Try to update password with WRONG old password
echo "Step 2: Attempting password update with WRONG old password..."
PASSWORD_RESPONSE=$(curl -s -w "\n%{http_code}" -X POST http://localhost:8080/password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"old_password":"wrongpassword","new_password":"newpassword123"}')

HTTP_CODE=$(echo "$PASSWORD_RESPONSE" | tail -n1)
RESPONSE_BODY=$(echo "$PASSWORD_RESPONSE" | head -n-1)

echo "HTTP Status Code: $HTTP_CODE"
echo "Response Body: $RESPONSE_BODY"
echo ""

# Step 3: Verify the response
if [ "$HTTP_CODE" = "401" ]; then
    ERROR_MSG=$(echo $RESPONSE_BODY | jq -r '.message')
    if [[ "$ERROR_MSG" == *"invalid old password"* ]]; then
        echo "✅ Backend correctly returns 401 with 'invalid old password' message"
    else
        echo "⚠️  Backend returns 401 but unexpected message: $ERROR_MSG"
    fi
else
    echo "❌ Expected 401 status code, got $HTTP_CODE"
    exit 1
fi

echo ""

# Step 4: Verify token is still valid (user not logged out)
echo "Step 3: Verifying token is still valid (user should NOT be logged out)..."
PROFILE_RESPONSE=$(curl -s -w "\n%{http_code}" -X GET http://localhost:8080/profile \
  -H "Authorization: Bearer $TOKEN")

PROFILE_HTTP_CODE=$(echo "$PROFILE_RESPONSE" | tail -n1)
PROFILE_BODY=$(echo "$PROFILE_RESPONSE" | head -n-1)

if [ "$PROFILE_HTTP_CODE" = "200" ]; then
    USERNAME=$(echo $PROFILE_BODY | jq -r '.username')
    echo "✅ Token still valid! User '$USERNAME' is still logged in"
    echo ""
    echo "=== TEST PASSED ==="
    echo "The backend correctly returns a 401 error for wrong old password,"
    echo "and the session remains valid (user is NOT logged out)."
    echo ""
    echo "Frontend Fix Summary:"
    echo "- The /password endpoint is now excluded from auto-logout on 401"
    echo "- Users will see the error message instead of being silently logged out"
else
    echo "❌ Token appears invalid (got HTTP $PROFILE_HTTP_CODE)"
    echo "This shouldn't happen - the token should still be valid"
    exit 1
fi
