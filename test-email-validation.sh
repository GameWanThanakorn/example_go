#!/bin/bash

echo "🧪 Testing Email Duplicate Validation"
echo "================================="

API_BASE="http://localhost:8080/api/v1"

echo "1️⃣ Testing user registration with new email..."
RESPONSE1=$(curl -s -X POST "$API_BASE/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }')

echo "Response: $RESPONSE1"
echo ""

echo "2️⃣ Testing user registration with SAME email (should fail)..."
RESPONSE2=$(curl -s -X POST "$API_BASE/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe", 
    "email": "john@example.com",
    "password": "password456"
  }')

echo "Response: $RESPONSE2"
echo ""

echo "3️⃣ Testing user registration with different email (should succeed)..."
RESPONSE3=$(curl -s -X POST "$API_BASE/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Smith",
    "email": "jane@example.com", 
    "password": "password789"
  }')

echo "Response: $RESPONSE3"
echo ""

echo "4️⃣ Testing login with first user..."
LOGIN_RESPONSE=$(curl -s -X POST "$API_BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }')

echo "Login Response: $LOGIN_RESPONSE"

# Extract token for testing protected endpoints
TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ ! -z "$TOKEN" ]; then
  echo ""
  echo "5️⃣ Testing get all users with JWT token..."
  USERS_RESPONSE=$(curl -s -X GET "$API_BASE/users" \
    -H "Authorization: Bearer $TOKEN")
  
  echo "Users Response: $USERS_RESPONSE"
fi

echo ""
echo "✅ Email validation tests completed!"