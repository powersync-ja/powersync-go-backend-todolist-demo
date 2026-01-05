# PowerSync Go Backend: Todo List Demo

## Overview

This repo contains a demo Go server application which has HTTP endpoints to authorize a PowerSync enabled application to sync data between a client device and a PostgreSQL, MySQL, MongoDB or Microsoft SQL Server database.

The endpoints are as follows:

**GET /api/auth/token**

PowerSync uses this endpoint to retrieve a JWT access token which is used for authentication.

**GET /api/auth/keys**

PowerSync uses this endpoint to validate the JWT returned from the endpoint above.

**POST /api/data**

PowerSync uses this endpoint to sync batch operations (PUT/PATCH/DELETE) that occurred on the client application.

**PUT /api/data**

PowerSync uses this endpoint to sync single upsert events that occurred on the client application.

**PATCH /api/data**

PowerSync uses this endpoint to sync single update events that occurred on the client application.

**DELETE /api/data**

PowerSync uses this endpoint to sync single delete events that occurred on the client application.

**PUT /api/data/checkpoint**

PowerSync uses this endpoint to create checkpoints for sync operations.

## Packages

**pgx** is used to interact with the PostgreSQL database when a client performs requests to the `/api/data` endpoint.

**go-sql-driver/mysql** is used to interact with the MySQL database when a client performs requests to the `/api/data` endpoint.

**mongo-go-driver** is used to interact with the MongoDB database when a client performs requests to the `/api/data` endpoint.

**go-mssqldb** is used to connect to a Microsoft SQL Server database to perform operations from the `/api/data` endpoint.

**go-jose** is used to sign the JWT which PowerSync uses for authorization.

## Requirements

Based on configuration, this app needs a PostgreSQL, MySQL, MongoDB or Microsoft SQL Server instance. Easiest is probably to use docker containers for these databases. Hosted free versions that can also be used:

- **PostgreSQL**: For a free version for testing/demo purposes, visit [Supabase](https://supabase.com).
- **MySQL**: For a free version for testing/demo purposes, visit [PlanetScale](https://planetscale.com) or [Railway](https://railway.app).
- **MongoDB**: For a free version for testing/demo purposes, visit [MongoDB Atlas](https://www.mongodb.com/cloud/atlas).
- **Microsoft SQL Server**: For a free version of Azure SQL for testing/demo purposes, visit [Azure SQL](https://azure.microsoft.com/en-us/products/azure-sql/database/).

## Running the app

1. Clone the repository

2. Follow the steps outlined in [PowerSync Custom Authentication Example → Generate a key-pair](https://docs.powersync.com/usage/installation/authentication-setup/custom-authentication#generate-a-key-pair) to get the keys you need for this app. This is an easy way to get started with this demo app. You can use your own public/private keys as well. **Note:** This backend will generate a temporary key pair for development purposes if the keys are not present in the environment variables. This should not be used in production.

3. Create a new `.env` file in the root project directory and add the required variables:
```bash
PORT=6060
DATABASE_TYPE=postgres
DATABASE_URI=postgres://user:pass@localhost:5432/mydb?sslmode=disable
POWERSYNC_URL=https://your-instance.powersync.com
POWERSYNC_PRIVATE_KEY=your_private_key
POWERSYNC_PUBLIC_KEY=your_public_key
JWT_ISSUER=your_issuer
```

4. Install dependencies
```bash
go mod download
```

5. Start App

Run the following to start the application:
```bash
go run cmd/api/main.go
```

This will start the app on `http://127.0.0.1:PORT`, where PORT is what you specify in your environment variables (default: 6060).

Test if the app is working by opening `http://127.0.0.1:6060/api/auth/token` in the browser.

You should get a JSON object as the response to that request.

## Connecting the app with PowerSync

This process is only designed for demo/testing purposes, and is not intended for production use. You won't be using ngrok to host your application and database.

1. Download and install [ngrok](https://ngrok.com/download)

2. Run the ngrok command to create a HTTPS tunnel to your local application
```bash
ngrok http 6060
```

This should create the tunnel and a new HTTPS URL should be available e.g.
```
ngrok by @inconshreveable                                                    (Ctrl+C to quit)

Session Status                online
Account                       Your Name (Plan: Free)
Version                       3.0.0
Region                        United States (us)
Web Interface                 http://127.0.0.1:4040
Forwarding                    http://your_id.ngrok-free.app -> http://localhost:6060
Forwarding                    https://your_id.ngrok-free.app -> http://localhost:6060

Connections                   ttl     opn     rt1     rt5     p50     p90
                              0       0       0.00    0.00    0.00    0.00
```

3. Open the PowerSync Dashboard and paste the Forwarding URL starting with HTTPS into the Credentials tab of your PowerSync instance e.g.

**JWKS URI**
```
https://your_id.ngrok-free.app/api/auth/keys/
```

Pay special attention to the URL, it should include the `/api/auth/keys/` path as this is used by the PowerSync server to validate tokens.

## Running Tests

Tests use a mock persistence layer and don't require a database connection:
```bash
go test -v ./test/...
```

## Docker

Build and run with Docker:
```bash
docker build -t powersync-go-backend .
docker run -p 6060:6060 \
  -e DATABASE_TYPE=postgres \
  -e DATABASE_URI="postgres://user:pass@host:5432/db" \
  -e POWERSYNC_PRIVATE_KEY="your_key" \
  powersync-go-backend
```