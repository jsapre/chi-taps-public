#!/bin/bash

# Verify email with OTP from logs/app.log
# Usage: ./02_verify_email.sh <OTP>
# Example: ./02_verify_email.sh 123456

OTP=${1:-"REPLACE_WITH_OTP_FROM_LOGS"}

curl -X POST http://localhost:8080/verify-email \
  -H "Content-Type: application/json" \
  -d "{
    \"username\": \"testuser\",
    \"otp\": \"$OTP\"
  }"

echo ""
echo "✓ Email verified. You can now login."
