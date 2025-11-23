# Basic Go API

Simple HTTP API that exposes a single endpoint to fetch coin balance for an account.

## Overview

- Endpoint: `GET /account/coins?username="<username>"`
- Authentication: `Authorization` header required (raw token string)
- Returns JSON with coin balance for the given username

## Prerequisites

- Go 1.18+ installed
- (Optional) curl or HTTP client for testing

## Running

1. Clone or create the project and put your Go code in the repo root.
2. Build and run:
    go build -o app
    ./app

By default the server listens on `:8080` (adjust in your code or via env/config).

## Authentication

Requests must include an `Authorization` header containing a raw token string (no "Bearer " prefix). Example:

- Raw token:
  Authorization: MY_TOKEN

Your server should validate the token string and return `401 Unauthorized` when missing/invalid.

## Endpoint

GET /account/coins?username="<username>"

Query parameters:
- username (required) — account username to look up (string)

Responses:
- 200 OK — success
  {
     "username": "alice",
     "coins": 123
  }
- 400 Bad Request — missing/invalid query param
  {
     "error": "username is required"
  }
- 401 Unauthorized — missing/invalid Authorization header
  {
     "error": "unauthorized"
  }
- 404 Not Found — user not found
  {
     "error": "user not found"
  }
- 500 Internal Server Error — unexpected error

## Example curl

curl -i -H "Authorization: MY_TOKEN" "http://localhost:8080/account/coins?username=alice"

## Notes

- Replace token validation and data lookup with your auth/data store logic.
- Secure transport (HTTPS) is recommended for production.
