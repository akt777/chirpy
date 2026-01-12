# Chirpy

Chirpy is a Go-based web server that powers a simple microblogging platform similar to Twitter/X. It exposes a REST API for creating users, logging in, posting “chirps”, and managing premium features.

## Requirements

Make sure you have the following installed:

1. [Go](https://go.dev/dl/)
2. [PostgreSQL](https://www.postgresql.org/download/) as the database
3. [Goose](https://github.com/pressly/goose) for database migrations
4. [SQLC](https://sqlc.dev/) for generating Go code to interact with the database

## Installation

```bash
Install Go module
- go get github.com/akt777/chirpy

Or Clone the repository

- git clone https://github.com/akt777/chirpy.git
- cd chirpy


## Configurations
- Create a .env file in the project root with the following variables:

    DB_URL="postgres://username:password@localhost:5432/chirpy?sslmode=disable"
    PLATFORM="dev"
    SECRET="your-secret-token"
    POLKA_KEY="your-32-character-hex-key"

- DB_URL: PostgreSQL connection string
- SECRET: used for signing tokens (you can generate one with openssl rand -base64 64)
- POLKA_KEY: 32-character hexadecimal value used to validate Polka webhooks


## Database and Migrations
Run your migrations using goose:

- goose -dir migrations postgres "$DB_URL" up

Generate database code using sqlc:

- sqlc generate


## Quick Start

- By default, the application listens on port 8080.

- Start the server:   >chirpy run

- Health check: GET http://localhost:8080/api/healthz

- Basic API Flow :
    1. Create a user

    - POST /api/users
    - Content-Type: application/json

    {
    "email": "your_email@example.com",
    "password": "password"
    }

    2. Log in

    - POST /api/login
    - Content-Type: application/json

    {
    "email": "your_email@example.com",
    "password": "password"
    }

    - The response will include tokens you can use for authenticated requests.

    3. Create a chirp

    - POST /api/chirps
    - Authorization: Bearer <access-token>
    - Content-Type: application/json

    {
    "body": "chirp content / the post you want to create"
    }

    4. List your chirps

    - GET /api/chirps
    - Authorization: Bearer <access-token>


## API Endpoints
1. Admin
    - GET /admin/metrics
    Returns basic request metrics for the application.

    - POST /admin/reset
    Resets the users table and deletes all user-related data (use with caution).

2. Auth & Users
    - POST /api/users
    Create a new user.

    - POST /api/login
    Log in and receive authentication tokens.

    - POST /api/refresh
    Refresh an access token.

    - POST /api/revoke
    Revoke an exposed/compromised refresh token.

    - PUT /api/users
    Update user credentials.

    - PUT /api/users
    Authorization: Bearer <access-token>
    Content-Type: application/json

    {
    "email": "updated_email@example.com",
    "password": "updated_password"
    }

3. Chirps
    - GET /api/chirps
    List chirps (optionally filtered, depending on implementation).

    - GET /api/chirps/{chirpID}
    Fetch a particular chirp by ID.

    - POST /api/chirps
    Create a new chirp (authenticated).

    - DELETE /api/chirps/{chirpID}
    Delete a chirp by ID (authenticated, typically only your own).

4. Payments / Premium
    - POST /api/polka/webhooks
    Handles Polka webhooks to upgrade users to premium (ChirpyRed).

    Example request body:

    {
    "event": "user.upgraded",
    "data": {
        "user_id": "your user id"
        }
    }
    