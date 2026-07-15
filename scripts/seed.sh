#!/bin/bash

# Ensure the server is running before executing this script!
# Usage: ./scripts/seed.sh

echo "🌱 Generating 10 random URLs and sending them to the API..."
echo "---------------------------------------------------------"

for i in {1..10}; do
  # Generate a random 8-character string for the URL
  RANDOM_STR=$(LC_ALL=C tr -dc 'a-zA-Z0-9' < /dev/urandom | head -c 8)
  URL="https://example.com/page_${RANDOM_STR}"
  
  echo "Request $i: Shortening $URL"
  
  # Call the API
  RESPONSE=$(curl -s -X POST http://localhost:8080/shorten \
    -H 'Content-Type: application/json' \
    -d "{\"url\":\"$URL\"}")
    
  echo "Response: $RESPONSE"
  echo "---"
  
  # Sleep for a tiny bit just to make it readable in the terminal
  sleep 0.2
done

echo "✅ Done! You can now check your database and Redis cache."
