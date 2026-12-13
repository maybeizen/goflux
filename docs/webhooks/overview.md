# GoFlux Webhooks & Credential Isolation

GoFlux treats Fluxer webhook tokens as sensitive credentials with strict separation from bot tokens.

## Authentication Modes

| Mode | Header | Used By |
| --- | --- | --- |
| Bot auth (`authBot`) | `Authorization: Bot <token>` | `ChannelWebhooks`, `WebhookCreate`, `GuildWebhooks`, `Webhook`, `WebhookEdit`, `WebhookDelete` |
| Webhook token (`authWebhookToken`) | None (token in path) | `WebhookWithToken`, `WebhookEditWithToken`, `WebhookDeleteWithToken`, `WebhookExecute`, `WebhookExecuteWithFiles`, `WebhookMessage`, `WebhookMessageEdit`, `WebhookMessageDelete` |
| Unauthenticated (`authNone`) | None | `Invite` (`GET /v1/invites/{code}`) |

Webhook-token-authenticated endpoints **never** attach a Bot `Authorization` header, even when called on a bot-authenticated `*rest.Client`.

## Standalone Webhook Execution (No Bot Token or Gateway)

```go
parsed, err := rest.ParseWebhookURL(os.Getenv("FLUXER_WEBHOOK_URL"), false)
if err != nil {
    log.Fatal(err)
}

client, err := rest.NewWebhookClient(rest.WebhookClientConfig{
    APIBaseURL: parsed.APIBaseURL,
})
if err != nil {
    log.Fatal(err)
}

msg, err := client.WebhookExecute(ctx, parsed.WebhookID, parsed.Token, model.ExecuteWebhookParams{
    Wait:    true,
    Content: "Deployment completed successfully.",
})
```

- **`Wait: true`**: Fluxer returns `200 OK` with `*model.Message`.
- **`Wait: false`**: Fluxer returns `204 No Content` and `WebhookExecute` returns `(nil, nil)`.
- **Attachments**: Use `WebhookExecuteWithFiles` to stream files through GoFlux's shared multipart pipeline without buffering entire files into memory.
- **Retry safety**: Ambiguous transport errors and non-replayable upload bodies are **never** automatically retried, preventing duplicate webhook messages. Server-confirmed `429` responses respect Fluxer's `Retry-After` and per-webhook rate-limit buckets keyed by `webhookID` (never the raw token).
- **Credential redaction**: `model.Webhook.String()`, `rest.ParsedWebhookURL.String()`, and all REST transport/request error paths redact both bot tokens and webhook tokens as `[REDACTED]`.
