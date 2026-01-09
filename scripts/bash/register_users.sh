#!/bin/bash

# Usage: ./register_users.sh [number_of_users] [base_url]
# Example: ./register_users.sh 10 http://localhost:8080

N=${1:-5}
BASE_URL=${2:-"http://localhost:8080"}

echo "Registering $N users to $BASE_URL..."

for i in $(seq 1 $N); do
  USERNAME="user_$i"
  PASSWORD="password_$i"
  FIRST_NAME="First_$i"
  LAST_NAME="Last_$i"
  EMAIL="user_$i@tnchi.com"
  MOBILE="555000$(printf "%04d" $i)"
  # Cycle through days 1-28 for DOB
  DAY=$(( (i % 28) + 1 ))
  DOB="1990-01-$(printf "%02d" $DAY)"

  echo -n "[$i/$N] Registering $USERNAME... "
  
  RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
    -H "Content-Type: application/json" \
    -d "{
      \"username\": \"$USERNAME\",
      \"password\": \"$PASSWORD\",
      \"first_name\": \"$FIRST_NAME\",
      \"last_name\": \"$LAST_NAME\",
      \"email\": \"$EMAIL\",
      \"mobile\": \"$MOBILE\",
      \"dob\": \"$DOB\"
    }")
    
  if [[ $RESPONSE == *"created"* ]]; then
    echo "Done."
  else
    echo "Failed: $RESPONSE"
  fi
done

echo "Finished registering $N users."
