# go-shop

A REST API for a small online shop written in Go. Data is stored in PostgreSQL (via GORM), authentication uses JWT, and product images are stored as local files.

## Features

- Image upload (JPEG, PNG, WebP; up to 10 MB) with optional `alt` text and `position`; images are served from `/uploads`
- User registration and login with bcrypt password hashing and JWT tokens
- Role-based access: public reads, authenticated cart, admin-only catalog changes
- Graceful shutdown on SIGINT / SIGTERM
- Configuration via environment variables or a `.env` file; Docker Compose setup included

## Build and run

```bash
# build
go build .

# run
./go-shop
```

Or run directly without building:

```bash
go run .
```

With Docker Compose (starts PostgreSQL and the API):

```bash
docker compose up --build
```

## Usage

### Configuration

Set the required variables in a `.env` file in the project root (or in the environment):

- `JWT_SECRET` is required — the program exits on startup if it is empty
- All other settings have defaults and can be overridden
- `.env` is loaded automatically; a missing file is not an error

### Authentication

Register with `POST /auth/register` and obtain a token with `POST /auth/login`. Send the token in protected requests:

```
Authorization: Bearer <token>
```

New users get the `user` role. Catalog write operations require the `admin` role; cart operations require any authenticated user.
