# pigeon
A system for delivering push notifications.

## Message delivery flow

This example follows a message from submission through a successful simulated delivery.

![Message delivery sequence through the API, PostgreSQL, Outbox, JetStream, and Worker](docs/images/message-delivery-flow.png)

## Run locally

Install Go 1.27.5 or later and Docker with Compose. Run these commands from the project root.

```bash
cp -n .env.example .env
```

Set `MSGMATE_POSTGRES_PASSWORD` in `.env`. For an existing database, use its current password.

```bash
docker compose up -d
```

Apply the migrations once when setting up a new database.

```bash
cat migrations/*.sql | docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 -U msgmate -d msgmate_lab -1 -f -
```

Start one process per terminal.

```bash
go run ./cmd/msgmate
go run ./cmd/outbox
go run ./cmd/worker
```

All three processes read `.env`. Set `MSGMATE_NATS_PORT` there to publish and connect to NATS on a different local port. Use `DATABASE_URL` or `NATS_URL` for custom endpoints. Shell environment variables override `.env` values for the same key.

The three processes log `API listening on http://127.0.0.1:8109`, `Outbox publisher started`, and `Worker started` when ready.

The API and the NATS server in `compose.yaml` bind to `127.0.0.1` and run without authentication. Keep them accessible only on your machine.

## Try it in Postman

Use `http://127.0.0.1:8109` as the base URL. For the two POST requests, choose **Body → raw → JSON**.

1. Send `POST /msg/templates` with the following body. Expect `201 Created` and save the response's `templateID` as a Postman variable named `templateID`.

   ```json
   {
     "sourceID": "postman-demo",
     "name": "Welcome email",
     "subject": "Welcome to Pigeon",
     "content": "Hello, {{.name}}!",
     "channel": 1
   }
   ```

2. Send `POST /msg/messages` with the following body. Expect `202 Accepted` with `status` set to `pending`. Save the response's `msgID` as a Postman variable named `msgID`.

   ```json
   {
     "to": "demo@example.com",
     "templateID": "{{templateID}}",
     "templateData": { "name": "Pigeon" }
   }
   ```

3. Send `GET /msg/messages/{{msgID}}`. Expect `200 OK`. Repeat the request after a few seconds to see `status` become `sent` when the Worker finishes the simulated delivery.

## Reset local data

This removes the PostgreSQL and NATS data volumes, including all database tables and queued messages.

```bash
./scripts/reset-db.sh
```

To start fresh, follow the startup steps above, including the migrations.
