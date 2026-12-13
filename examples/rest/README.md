# REST-Only Example

This example demonstrates using `discovery/` and `rest/` standalone without opening a Gateway connection.

## Hosted Fluxer (`https://fluxer.com`)

```sh
export FLUXER_BOT_TOKEN="<your-test-bot-token>"
export FLUXER_CHANNEL_ID="<your-test-channel-id>"

# Read-only: resolves /.well-known/fluxer, fetches @me and channel metadata.
go run ./examples/rest

# Explicit opt-in to send a text message:
go run ./examples/rest -send "Hello from GoFlux!"
```

## Self-Hosted Instance or Explicit Override

```sh
# Via /.well-known/fluxer discovery on a self-hosted instance:
export FLUXER_INSTANCE_URL="https://chat.example.com"

# Or skip discovery with an explicit API base URL:
export FLUXER_API_BASE_URL="https://chat.example.com/api/v1"

# For local development over plaintext HTTP only:
go run ./examples/rest -allow-insecure-http
```

## Error Handling

Structured Fluxer HTTP errors are returned as `*model.APIError` (inspectable via `errors.As` / `errors.Is`) with `StatusCode`, string `Code`, `Message`, and `Errors` field details. Never commit tokens or run this example against production communities without authorization.
