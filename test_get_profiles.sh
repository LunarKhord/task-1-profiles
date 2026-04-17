#!/bin/bash

BASE_URL="http://127.0.0.1:8080/api/profiles"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Existing IDs (from your database)
EXISTING_IDS=(
    "019d9b1d-39e4-7b10-b24b-ae213fccdacf"
    "019d9b1d-5004-71b4-bbc4-4595ac5b8b85"
)

# Non‑existing IDs (freshly generated UUID v7 style)
NON_EXISTING_IDS=(
    "019d9b1d-0000-7000-0000-000000000000"
    "019d9b1d-ffff-7fff-bfff-ffffffffffff"
)

echo "========================================="
echo "Testing GET $BASE_URL/{id}"
echo "========================================="
echo ""

# Function to test a single ID
test_id() {
    local id=$1
    local description=$2

    echo -e "${YELLOW}Testing $description${NC}"
    echo "ID: $id"
    echo "-----------------------------------------"

    # Make request and capture status code and body
    response=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/$id")
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    # Display status code with color
    if [[ "$http_code" == "200" ]]; then
        echo -e "Status: ${GREEN}$http_code OK${NC}"
        # Pretty-print JSON if jq is available
        if command -v jq &> /dev/null; then
            echo "$body" | jq '.'
        else
            echo "$body"
        fi
    elif [[ "$http_code" == "404" ]]; then
        echo -e "Status: ${YELLOW}$http_code Not Found${NC}"
        echo "$body"
    else
        echo -e "Status: ${RED}$http_code${NC}"
        echo "$body"
    fi

    echo ""
    echo ""
}

# Test existing IDs
echo ">>> EXISTING PROFILES <<<"
echo ""
for id in "${EXISTING_IDS[@]}"; do
    test_id "$id" "Existing Profile"
done

# Test non‑existing IDs
echo ">>> NON‑EXISTING PROFILES <<<"
echo ""
for id in "${NON_EXISTING_IDS[@]}"; do
    test_id "$id" "Non‑existing Profile"
done

echo "========================================="
echo "All tests completed."
echo "========================================="
