#!/bin/bash

# Test script for /api/profiles endpoint
# Usage: ./test_profiles.sh

BASE_URL="http://127.0.0.1:8080/api/profiles"

# Colors for output (optional)
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Names to test
names=("Sophia" "Michael" "Jordan" "Ava" "Wei")

echo "========================================="
echo "Testing POST $BASE_URL"
echo "========================================="
echo ""

for name in "${names[@]}"; do
    echo -e "${YELLOW}Testing name: ${name}${NC}"
    echo "-----------------------------------------"
    
    # Make the request and capture status code and body
    response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL" \
        -H "Content-Type: application/json" \
        -d "{\"name\":\"$name\"}")
    
    # Extract status code (last line)
    http_code=$(echo "$response" | tail -n1)
    # Extract body (all but last line)
    body=$(echo "$response" | sed '$d')
    
    # Display status code with color
    if [[ "$http_code" == "201" ]]; then
        echo -e "Status: ${GREEN}$http_code Created${NC}"
    elif [[ "$http_code" == "200" ]]; then
        echo -e "Status: ${GREEN}$http_code OK (Already exists)${NC}"
    else
        echo -e "Status: ${RED}$http_code${NC}"
    fi
    
    # Pretty-print JSON if jq is available, otherwise raw
    if command -v jq &> /dev/null; then
        echo "$body" | jq '.'
    else
        echo "$body"
    fi
    
    echo ""
    echo ""
done

echo "========================================="
echo "All tests completed."
echo "========================================="