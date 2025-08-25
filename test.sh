#!/bin/bash

# Performance Test Script for Redis vs SQL
echo "=== Redis vs SQL Performance Test ==="
echo ""

# Base URL
BASE_URL="http://localhost:8080"
PHONE="+84900074692"

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}Testing server health...${NC}"
curl -s "$BASE_URL/health" | jq .
echo ""

echo -e "${YELLOW}1. Testing SQL Direct Query${NC}"
echo "curl $BASE_URL/api/v1/user/phone/$PHONE/sql"
curl -s "$BASE_URL/api/v1/user/phone/$PHONE/sql" | jq .
echo ""

echo -e "${YELLOW}2. Testing Redis Query (first time - cache miss)${NC}"
echo "curl $BASE_URL/api/v1/user/phone/$PHONE/redis"
curl -s "$BASE_URL/api/v1/user/phone/$PHONE/redis" | jq .
echo ""

echo -e "${YELLOW}3. Testing Redis Query (second time - cache hit)${NC}"
echo "curl $BASE_URL/api/v1/user/phone/$PHONE/redis"
curl -s "$BASE_URL/api/v1/user/phone/$PHONE/redis" | jq .
echo ""

echo -e "${YELLOW}4. Performance Comparison${NC}"
echo "curl $BASE_URL/api/v1/user/phone/$PHONE/compare"
curl -s "$BASE_URL/api/v1/user/phone/$PHONE/compare" | jq .
echo ""

echo -e "${GREEN}5. Running Benchmark (100 iterations)${NC}"
echo "curl $BASE_URL/api/v1/benchmark/100"
curl -s "$BASE_URL/api/v1/benchmark/100" | jq .
echo ""

echo -e "${GREEN}Performance testing completed!${NC}"
