# Fluxer API Coverage Matrix

- **Baseline date:** `2026-12-12`
- **Target Fluxer server version:** `2026.1212.230836`
- **OpenAPI 3.1.0 SHA-256:** `2b553951720ec30b23056e71f77a739e5ebfa82710321ecdd7d1d8e9e00dd8a6` (see `spec/manifest.json`)
- **Machine-readable source:** [`docs/api/coverage.json`](coverage.json)
- **Verification note:** `tested` entries are verified against offline `httptest`/WebSocket contract fixtures; live server testing is tracked separately.

## Summary

| Surface | Total Bot-Applicable | Implemented | Tested (Offline Contract) |
| --- | ---: | ---: | ---: |
| REST Operations | 153 | 30 | 30 |
| Gateway Opcodes | 18 | 10 | 10 |
| Gateway Dispatch Events (typed Phase 2B) | 68 | 0 | 0 |

Status values: `unsupported`, `unknown`, `planned`, `implemented`, `tested`.

## Intentional Exclusions (Not Supported on Fluxer / Out of Scope)

| Feature | Status | Reason |
| --- | --- | --- |
| Slash commands / Application commands / Interactions / Modals / Message Components | `unsupported` | Not present in Fluxer OpenAPI 3.1.0 (2026.1212.230836) or Gateway protocol. |
| Discord Gateway Intents bitmask | `unsupported` | Fluxer Gateway has no intents bitmask; uses ignored_events, flags, and Lazy Request. |
| Discord UDP/RTP/AEAD voice protocol | `unsupported` | Fluxer voice uses LiveKit media grants (and P2P ICE for direct calls). |
| User-only sessionToken routes (238 operations) and user-client-only Gateway events | `unsupported` | Out of scope per GOAL.md (no user-account automation/self-bots). |

## REST Operations Inventory (Bot-Applicable)

| ID | Method & Path | Auth | Capability / Version | Models | SDK Method | Test | Status | Source |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `getWellKnownFluxer` | `GET /.well-known/fluxer` | `none` | `fluxer-v1 (2026.1212.230836)` | `discovery.WellKnownDocument`, `discovery.ResolvedInstance` | `discovery.Resolver.Resolve` | discovery/discovery_test.go (offline httptest) | `tested` | [spec](https://docs.fluxer.com/http-api/instance/) |
| `get_current_user_applications` | `GET /v1/applications/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `refresh_attachment_urls` | `POST /v1/attachments/refresh-urls` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `logout_user` | `POST /v1/auth/logout` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_channel` | `GET /v1/channels/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.Channel` | `rest.Client.Channel` | rest/users_channels_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_channel` | `PATCH /v1/channels/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ModifyChannelParams`, `model.Channel` | `rest.Client.ChannelEdit` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_channel` | `DELETE /v1/channels/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.DeleteChannelParams` | `rest.Client.ChannelDelete` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `request_presigned_message_attachment_uploads` | `POST /v1/channels/{channel_id}/attachments` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `abort_multipart_message_attachment_uploads` | `POST /v1/channels/{channel_id}/attachments/abort` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `complete_multipart_message_attachment_uploads` | `POST /v1/channels/{channel_id}/attachments/complete` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_channel_follower_stats` | `GET /v1/channels/{channel_id}/follower-stats` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `follow_channel` | `POST /v1/channels/{channel_id}/followers` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_channel_invites` | `GET /v1/channels/{channel_id}/invites` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.Invite` | `rest.Client.ChannelInvites` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_channel_invite` | `POST /v1/channels/{channel_id}/invites` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.CreateInviteParams`, `model.Invite` | `rest.Client.ChannelInviteCreate` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_messages` | `GET /v1/channels/{channel_id}/messages` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ListMessagesParams`, `model.Message` | `rest.Client.ChannelMessages` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `send_message` | `POST /v1/channels/{channel_id}/messages` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.CreateMessageParams`, `rest.File`, `model.Message` | `rest.Client.ChannelMessageSend / ChannelMessageSendWithFiles` | rest/messages_test.go + rest/multipart_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `clear_channel_read_state` | `DELETE /v1/channels/{channel_id}/messages/ack` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `bulk_delete_messages` | `POST /v1/channels/{channel_id}/messages/bulk-delete` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.BulkDeleteMessagesParams` | `rest.Client.ChannelMessagesBulkDelete` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `bulk_delete_my_messages_in_channel` | `POST /v1/channels/{channel_id}/messages/bulk-delete-mine` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_pinned_messages` | `GET /v1/channels/{channel_id}/messages/pins` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ListPinsParams`, `model.ChannelPinsPage` | `rest.Client.ChannelMessagesPinned` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `purge_personal_notes_messages` | `POST /v1/channels/{channel_id}/messages/purge` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_message` | `GET /v1/channels/{channel_id}/messages/{message_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.Message` | `rest.Client.ChannelMessage` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `edit_message` | `PATCH /v1/channels/{channel_id}/messages/{message_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.EditMessageParams`, `rest.File`, `model.Message` | `rest.Client.ChannelMessageEdit / ChannelMessageEditWithFiles` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_message` | `DELETE /v1/channels/{channel_id}/messages/{message_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.ChannelMessageDelete` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_message_attachment` | `DELETE /v1/channels/{channel_id}/messages/{message_id}/attachments/{attachment_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `crosspost_message` | `POST /v1/channels/{channel_id}/messages/{message_id}/crosspost` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.Message` | `rest.Client.ChannelMessageCrosspost` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_message_crosspost_source` | `GET /v1/channels/{channel_id}/messages/{message_id}/crosspost-source` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_all_reactions` | `DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.MessageReactionsRemoveAll` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_reaction_users` | `GET /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ReactionEmoji`, `model.ListReactionUsersParams`, `model.User` | `rest.Client.MessageReactions` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_all_reactions_for_emoji` | `DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ReactionEmoji` | `rest.Client.MessageReactionsRemoveEmoji` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `add_reaction` | `PUT /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ReactionEmoji` | `rest.Client.MessageReactionAdd` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_own_reaction` | `DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ReactionEmoji` | `rest.Client.MessageReactionRemoveOwn` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_reaction_users_v2` | `GET /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/users` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_reaction` | `DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/{target_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ReactionEmoji` | `rest.Client.MessageReactionRemoveUser` | rest/reactions_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `start_thread_from_message` | `POST /v1/channels/{channel_id}/messages/{message_id}/threads` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `set_channel_permission_overwrite` | `PUT /v1/channels/{channel_id}/permissions/{overwrite_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.SetPermissionOverwriteParams` | `rest.Client.ChannelPermissionSet` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_channel_permission_overwrite` | `DELETE /v1/channels/{channel_id}/permissions/{overwrite_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.ChannelPermissionDelete` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `acknowledge_pins` | `POST /v1/channels/{channel_id}/pins/ack` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `pin_message` | `PUT /v1/channels/{channel_id}/pins/{message_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.ChannelMessagePin` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `unpin_message` | `DELETE /v1/channels/{channel_id}/pins/{message_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.ChannelMessageUnpin` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_poll_answer_voters` | `GET /v1/channels/{channel_id}/polls/{message_id}/answers/{answer_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `end_poll` | `POST /v1/channels/{channel_id}/polls/{message_id}/expire` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_channel_post_data` | `POST /v1/channels/{channel_id}/post-data` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `add_group_dm_recipient` | `PUT /v1/channels/{channel_id}/recipients/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_group_dm_recipient` | `DELETE /v1/channels/{channel_id}/recipients/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_channel_slowmode_state` | `GET /v1/channels/{channel_id}/slowmode` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_forum_tag` | `POST /v1/channels/{channel_id}/tags` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_forum_tag` | `PUT /v1/channels/{channel_id}/tags/{tag_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_forum_tag` | `DELETE /v1/channels/{channel_id}/tags/{tag_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_thread_members` | `GET /v1/channels/{channel_id}/thread-members` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `join_thread` | `PUT /v1/channels/{channel_id}/thread-members/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `leave_thread` | `DELETE /v1/channels/{channel_id}/thread-members/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_thread_member` | `GET /v1/channels/{channel_id}/thread-members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `add_thread_member` | `PUT /v1/channels/{channel_id}/thread-members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_thread_member` | `DELETE /v1/channels/{channel_id}/thread-members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `start_thread` | `POST /v1/channels/{channel_id}/threads` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_private_archived_threads` | `GET /v1/channels/{channel_id}/threads/archived/private` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_public_archived_threads` | `GET /v1/channels/{channel_id}/threads/archived/public` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `search_threads` | `GET /v1/channels/{channel_id}/threads/search` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `indicate_typing` | `POST /v1/channels/{channel_id}/typing` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | `rest.Client.ChannelTyping` | rest/messages_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_joined_private_archived_threads` | `GET /v1/channels/{channel_id}/users/@me/threads/archived/private` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_channel_webhooks` | `GET /v1/channels/{channel_id}/webhooks` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_webhook` | `POST /v1/channels/{channel_id}/webhooks` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_discovery_categories` | `GET /v1/discovery/categories` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `search_discovery_guilds` | `GET /v1/discovery/guilds` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_emoji_metadata` | `GET /v1/emojis/{emoji_id}/metadata` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_emoji_source` | `GET /v1/emojis/{emoji_id}/source` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_experiments` | `GET /v1/experiments` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_gateway_bot` | `GET /v1/gateway/bot` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.GatewayBot`, `model.SessionStartLimit` | `rest.Client.GatewayBot` | rest/gateway_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_guild` | `GET /v1/guilds/{guild_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild` | `PATCH /v1/guilds/{guild_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_audit_logs` | `GET /v1/guilds/{guild_id}/audit-logs` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_bans` | `GET /v1/guilds/{guild_id}/bans` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_guild_ban` | `GET /v1/guilds/{guild_id}/bans/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `ban_guild_member` | `PUT /v1/guilds/{guild_id}/bans/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `unban_guild_member` | `DELETE /v1/guilds/{guild_id}/bans/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_channels` | `GET /v1/guilds/{guild_id}/channels` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.Channel` | `rest.Client.GuildChannels` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_guild_channel` | `POST /v1/guilds/{guild_id}/channels` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.CreateChannelParams`, `model.Channel` | `rest.Client.GuildChannelCreate` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_channel_positions` | `PATCH /v1/guilds/{guild_id}/channels` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.ChannelPositionUpdate` | `rest.Client.GuildChannelPositionsEdit` | rest/channels_invites_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_guild` | `POST /v1/guilds/{guild_id}/delete` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_discovery_status` | `GET /v1/guilds/{guild_id}/discovery` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `apply_for_discovery` | `POST /v1/guilds/{guild_id}/discovery` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `edit_discovery_application` | `PATCH /v1/guilds/{guild_id}/discovery` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `withdraw_discovery_application` | `DELETE /v1/guilds/{guild_id}/discovery` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_emojis` | `GET /v1/guilds/{guild_id}/emojis` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_guild_emoji` | `POST /v1/guilds/{guild_id}/emojis` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `bulk_create_guild_emojis` | `POST /v1/guilds/{guild_id}/emojis/bulk` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `clone_guild_emoji` | `POST /v1/guilds/{guild_id}/emojis/clone` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_emoji` | `PATCH /v1/guilds/{guild_id}/emojis/{emoji_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_guild_emoji` | `DELETE /v1/guilds/{guild_id}/emojis/{emoji_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_invites` | `GET /v1/guilds/{guild_id}/invites` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_members` | `GET /v1/guilds/{guild_id}/members` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `search_guild_members` | `POST /v1/guilds/{guild_id}/members-search` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_current_guild_member` | `GET /v1/guilds/{guild_id}/members/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_current_guild_member` | `PATCH /v1/guilds/{guild_id}/members/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `add_current_guild_member_role` | `PUT /v1/guilds/{guild_id}/members/@me/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_current_guild_member_role` | `DELETE /v1/guilds/{guild_id}/members/@me/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_guild_member` | `GET /v1/guilds/{guild_id}/members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_member` | `PATCH /v1/guilds/{guild_id}/members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_guild_member` | `DELETE /v1/guilds/{guild_id}/members/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `add_guild_member_role` | `PUT /v1/guilds/{guild_id}/members/{user_id}/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `remove_guild_member_role` | `DELETE /v1/guilds/{guild_id}/members/{user_id}/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_roles` | `GET /v1/guilds/{guild_id}/roles` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_guild_role` | `POST /v1/guilds/{guild_id}/roles` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_role_positions` | `PATCH /v1/guilds/{guild_id}/roles` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_role_hoist_positions` | `PATCH /v1/guilds/{guild_id}/roles/hoist-positions` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `reset_role_hoist_positions` | `DELETE /v1/guilds/{guild_id}/roles/hoist-positions` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_role` | `PATCH /v1/guilds/{guild_id}/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_guild_role` | `DELETE /v1/guilds/{guild_id}/roles/{role_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_self_assignable_roles` | `PUT /v1/guilds/{guild_id}/self-assignable-roles` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_stickers` | `GET /v1/guilds/{guild_id}/stickers` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_guild_sticker` | `POST /v1/guilds/{guild_id}/stickers` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `bulk_create_guild_stickers` | `POST /v1/guilds/{guild_id}/stickers/bulk` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `clone_guild_sticker` | `POST /v1/guilds/{guild_id}/stickers/clone` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_sticker` | `PATCH /v1/guilds/{guild_id}/stickers/{sticker_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_guild_sticker` | `DELETE /v1/guilds/{guild_id}/stickers/{sticker_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_active_threads` | `GET /v1/guilds/{guild_id}/threads/active` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `transfer_guild_ownership` | `POST /v1/guilds/{guild_id}/transfer-ownership` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_guild_vanity_url` | `GET /v1/guilds/{guild_id}/vanity-url` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_guild_vanity_url` | `PATCH /v1/guilds/{guild_id}/vanity-url` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_current_user_voice_state` | `GET /v1/guilds/{guild_id}/voice-states/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_current_user_voice_state` | `PATCH /v1/guilds/{guild_id}/voice-states/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_user_voice_state` | `GET /v1/guilds/{guild_id}/voice-states/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_user_voice_state` | `PATCH /v1/guilds/{guild_id}/voice-states/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guild_webhooks` | `GET /v1/guilds/{guild_id}/webhooks` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_invite` | `GET /v1/invites/{invite_code}` | `none_or_optional` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `accept_invite` | `POST /v1/invites/{invite_code}` | `none_or_optional` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_invite` | `DELETE /v1/invites/{invite_code}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `visit_invite_guild` | `POST /v1/invites/{invite_code}/visit` | `none_or_optional` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_oauth_applications_me` | `GET /v1/oauth2/applications/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `search_messages` | `POST /v1/search/messages` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_stage_instance` | `POST /v1/stage-instances` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_stage_instance` | `GET /v1/stage-instances/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_stage_instance` | `PATCH /v1/stage-instances/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_stage_instance` | `DELETE /v1/stage-instances/{channel_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_sticker_metadata` | `GET /v1/stickers/{sticker_id}/metadata` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_sticker_source` | `GET /v1/stickers/{sticker_id}/source` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_current_user` | `GET /v1/users/@me` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | `model.User` | `rest.Client.CurrentUser` | rest/users_channels_test.go (offline httptest) | `tested` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_private_channels` | `GET /v1/users/@me/channels` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `create_private_channel` | `POST /v1/users/@me/channels` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `preload_messages_for_channels_alt` | `POST /v1/users/@me/channels/messages/preload` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `pin_direct_message_channel` | `PUT /v1/users/@me/channels/{channel_id}/pin` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `unpin_direct_message_channel` | `DELETE /v1/users/@me/channels/{channel_id}/pin` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `list_guilds` | `GET /v1/users/@me/guilds` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `leave_guild` | `DELETE /v1/users/@me/guilds/{guild_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `bulk_delete_my_messages_in_guild` | `POST /v1/users/@me/guilds/{guild_id}/messages/bulk-delete-mine` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `preload_messages_for_channels` | `POST /v1/users/@me/preload-messages` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `check_username_tag_availability` | `GET /v1/users/check-tag` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_user_profile` | `GET /v1/users/{target_id}/profile` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_user_by_id` | `GET /v1/users/{user_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `get_webhook` | `GET /v1/webhooks/{webhook_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `update_webhook` | `PATCH /v1/webhooks/{webhook_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |
| `delete_webhook` | `DELETE /v1/webhooks/{webhook_id}` | `bot_token` | `fluxer-v1 (2026.1212.230836)` | — | — | — | `planned` | [spec](https://fluxer.com/api/v1/openapi.json) |

## Gateway Opcodes Inventory

| Op | Name | Direction | Required Fields | Semantics | Model | Test | Status | Source |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- |
| `0` | Dispatch | `S->C` | `op`, `t`, `d` | Server event dispatch; s present except RATE_LIMITED on Identify | `gateway.DispatchEvent` | gateway/client_test.go (offline WS + fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `1` | Heartbeat | `C<->S` | `op`, `d` | Client sends last processed seq (or null); prunes server replay buffer up to seq. Server sends at 90% interval if unacked. | `gateway.OpcodeHeartbeat` | gateway/client_test.go (offline WS + fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `2` | Identify | `C->S` | `op`, `d.token`, `d.properties` | Authenticate session with raw bot token (no Bot prefix), properties, optional ignored_events/flags/shard/presence. No intents. | `gateway.IdentifyData` | gateway/client_test.go (offline WS + fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `3` | Presence Update | `C->S` | `op`, `d.status` | Update bot presence status/custom_status; 5/20s limit. | `gateway.PresenceUpdateData` | gateway/client_test.go (offline WS) | `tested` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `4` | Voice State Update | `C->S` | `op`, `d.guild_id`, `d.channel_id` | Join/move/update/leave voice channel; supports connection_id. | — | — | `planned` | [docs](https://docs.fluxer.com/voice/) |
| `5` | Voice Server Ping | `Reserved` | — | Reserved; sending closes connection with 4001. | — | — | `unsupported` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `6` | Resume | `C->S` | `op`, `d.token`, `d.session_id`, `d.seq` | Resume retained session within 60s window. | `gateway.ResumeData` | gateway/client_test.go (offline fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `7` | Reconnect | `S->C` | `op` | Server drain notice followed by close 4000; client should reconnect and Resume. | `gateway.OpcodeReconnect` | gateway/client_test.go (offline fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `8` | Request Guild Members | `C->S` | `op`, `d.guild_id` | Request member chunks -> GUILD_MEMBERS_CHUNK. | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `9` | Invalid Session | `S->C` | `op`, `d` | Always d:false on Fluxer; socket remains open for fresh Identify. | `gateway.OpcodeInvalidSession` | gateway/client_test.go (offline fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `10` | Hello | `S->C` | `op`, `d.heartbeat_interval` | Sent immediately on connect; client must Identify/Resume within 1 interval. | `gateway.HelloData` | gateway/client_test.go (offline WS + fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `11` | Heartbeat ACK | `S->C` | `op` | Acknowledges client Heartbeat. | `gateway.OpcodeHeartbeatACK` | gateway/client_test.go (offline WS + fakeConn) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `12` | Gateway Error | `S->C` | `op`, `d.code`, `d.message` | Non-fatal voice join/update refusal; socket remains open. | `gateway.GatewayErrorData` | gateway/client_test.go (offline WS) | `tested` | [docs](https://docs.fluxer.com/gateway/opcodes-and-close-codes/) |
| `13` | Voice Signal | `C->S` | `op`, `d` | P2P voice signaling payload. | — | — | `unsupported` | [docs](https://docs.fluxer.com/voice/) |
| `14` | Lazy Request | `C->S` | `op`, `d.guild_id` | Guild/channel/presence/stage subscriptions. | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `15` | Request Guild Counts | `C->S` | `op`, `d` | Requests guild counts -> GUILD_COUNTS_UPDATE. | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `16` | Request Channel Member Counts | `C->S` | `op`, `d` | Requests channel member counts -> CHANNEL_MEMBER_COUNTS_UPDATE. | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/commands/) |
| `28` | Request Forum Unreads | `C->S` | `op`, `d` | Requests forum unreads -> FORUM_UNREADS. | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/commands/) |

## Gateway Dispatch Events Inventory (`op: 0`, Bot-Relevant)

| Op / Type | Direction | Required Fields | Semantics | Model | Test | Status | Source |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `0 / READY` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event READY | `events.Ready` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / RESUMED` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event RESUMED | `events.Resumed` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / RATE_LIMITED` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event RATE_LIMITED | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / USER_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event USER_UPDATE | `events.UserUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_CREATE | `events.GuildCreate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_SYNC` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_SYNC | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_UPDATE | `events.GuildUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_DELETE | `events.GuildDelete` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_HEALTH_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_HEALTH_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_ROLE_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_ROLE_CREATE | `events.GuildRoleCreate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_ROLE_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_ROLE_UPDATE | `events.GuildRoleUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_ROLE_UPDATE_BULK` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_ROLE_UPDATE_BULK | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_ROLE_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_ROLE_DELETE | `events.GuildRoleDelete` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_EMOJIS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_EMOJIS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_STICKERS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_STICKERS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_CREATE | `events.ChannelCreate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_UPDATE | `events.ChannelUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_UPDATE_BULK` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_UPDATE_BULK | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_DELETE | `events.ChannelDelete` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_RECIPIENT_ADD` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_RECIPIENT_ADD | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_RECIPIENT_REMOVE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_RECIPIENT_REMOVE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / WEBHOOKS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event WEBHOOKS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / INVITE_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event INVITE_CREATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / INVITE_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event INVITE_DELETE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_CREATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_DELETE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_LIST_SYNC` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_LIST_SYNC | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_MEMBER_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_MEMBER_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_MEMBERS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_MEMBERS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / THREAD_MEMBER_LIST_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event THREAD_MEMBER_LIST_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / FORUM_UNREADS` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event FORUM_UNREADS | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_MEMBER_ADD` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_MEMBER_ADD | `events.GuildMemberAdd` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_MEMBER_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_MEMBER_UPDATE | `events.GuildMemberUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_MEMBER_REMOVE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_MEMBER_REMOVE | `events.GuildMemberRemove` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_MEMBERS_CHUNK` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_MEMBERS_CHUNK | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_MEMBER_LIST_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_MEMBER_LIST_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_AUDIT_LOG_ENTRY_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_AUDIT_LOG_ENTRY_CREATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_BAN_ADD` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_BAN_ADD | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_BAN_REMOVE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_BAN_REMOVE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / PRESENCE_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event PRESENCE_UPDATE | `events.PresenceUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / PASSIVE_UPDATES` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event PASSIVE_UPDATES | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_CREATE | `events.MessageCreate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_UPDATE | `events.MessageUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_DELETE | `events.MessageDelete` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_DELETE_BULK` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_DELETE_BULK | `events.MessageDeleteBulk` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_REACTION_ADD` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_REACTION_ADD | `events.MessageReactionAdd` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_REACTION_ADD_MANY` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_REACTION_ADD_MANY | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_REACTION_REMOVE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_REACTION_REMOVE | `events.MessageReactionRemove` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_REACTION_REMOVE_ALL` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_REACTION_REMOVE_ALL | `events.MessageReactionRemoveAll` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_REACTION_REMOVE_EMOJI` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_REACTION_REMOVE_EMOJI | `events.MessageReactionRemoveEmoji` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_POLL_VOTE_ADD` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_POLL_VOTE_ADD | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_POLL_VOTE_REMOVE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_POLL_VOTE_REMOVE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_POLL_VOTE_ADD_MANY` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_POLL_VOTE_ADD_MANY | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / MESSAGE_POLL_VOTE_REMOVE_MANY` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event MESSAGE_POLL_VOTE_REMOVE_MANY | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / TYPING_START` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event TYPING_START | `events.TypingStart` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_PINS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_PINS_UPDATE | `events.ChannelPinsUpdate` | events/models_registry_test.go (offline) | `tested` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / VOICE_STATE_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event VOICE_STATE_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / VOICE_SERVER_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event VOICE_SERVER_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / VOICE_JOIN_QUEUED` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event VOICE_JOIN_QUEUED | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_INSTANCE_CREATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_INSTANCE_CREATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_INSTANCE_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_INSTANCE_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_INSTANCE_DELETE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_INSTANCE_DELETE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_COUNTS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_COUNTS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_VOICE_STATES_SYNC` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_VOICE_STATES_SYNC | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / STAGE_AUDIENCE_LIST_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event STAGE_AUDIENCE_LIST_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / GUILD_COUNTS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event GUILD_COUNTS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
| `0 / CHANNEL_MEMBER_COUNTS_UPDATE` | `S->C` | `op`, `t`, `d` | Fluxer Gateway dispatch event CHANNEL_MEMBER_COUNTS_UPDATE | — | — | `planned` | [docs](https://docs.fluxer.com/gateway/overview/) |
