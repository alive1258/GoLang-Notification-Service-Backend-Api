#!/usr/bin/env bash
set -euo pipefail

API="${API:-http://localhost:8080}"

echo "Registering owner..."
curl -s -X POST "$API/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email":"owner@example.com","password":"password123","full_name":"Owner","org_name":"Demo Org"}' | jq .

echo "Logging in..."
TOKEN=$(curl -s -X POST "$API/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"owner@example.com","password":"password123"}' | jq -r .data.access_token)

echo "Creating API key..."
API_KEY=$(curl -s -X POST "$API/api/v1/api-keys" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"demo","scopes":"notifications:write,notifications:read"}' | jq -r .data.api_key)

echo "API KEY: $API_KEY"

echo "Creating template..."
curl -s -X POST "$API/api/v1/templates" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"code":"welcome","name":"Welcome","channel":"email","locale":"en","subject":"Welcome {{name}}","body":"Hello {{name}}, welcome!","body_html":"<p>Hello {{name}}, welcome!</p>"}' | jq .

echo "Sending notification..."
curl -s -X POST "$API/api/v1/notifications" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"channel":"email","recipient":"user@example.com","template_code":"welcome","variables":{"name":"Alice"},"idempotency_key":"seed-1"}' | jq .