# alertmanager-slack-threader

[![CI](https://github.com/MU5A/alertmanager-slack-threader/actions/workflows/ci.yml/badge.svg)](https://github.com/MU5A/alertmanager-slack-threader/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-Apache--2.0-blue)

Alertmanager's Slack integration posts every notification as a brand new
top-level message. In any moderately busy channel, that makes the channel
unreadable within a day: the same alert firing repeatedly, or resolving,
buries the conversation in noise instead of updating one place.

This is a small relay that sits between Alertmanager and Slack: the first
notification for an alert group posts a new message, every later
notification for that same group (more alerts firing, or the group
resolving) replies into that message's thread instead.

> **Update, 2026-09-29:** Alertmanager merged native support for this
> ([`post_updates_to_thread`](https://github.com/prometheus/alertmanager/pull/5540),
> closing [#3221](https://github.com/prometheus/alertmanager/issues/3221)).
> It's implemented on top of the same clustered `nflog` store Alertmanager
> already uses for `update_message`, so it stays correct across replicas in a
> way an external relay structurally can't match. If you're on a recent
> enough Alertmanager and already using the bot-token Slack flow, use the
> native option instead, it's the better long-term choice. This relay still
> works and this repo isn't going anywhere, but for new setups the native
> option should be your first stop.

## Why this exists

Two long-open issues document this exact pain with real demand and no
resolution:

- [prometheus/alertmanager#3221](https://github.com/prometheus/alertmanager/issues/3221),
  open since January 2023, includes a working proof-of-concept that got no
  maintainer response for four months
- [prometheus/alertmanager#2165](https://github.com/prometheus/alertmanager/issues/2165),
  the same request, open since 2020

Alertmanager already supports arbitrary `webhook_configs`, so the clean fix
is a small relay service, not a fork of Alertmanager itself.

## How it works

```
Alertmanager --webhook--> alertmanager-slack-threader --Slack Web API--> #channel
```

1. Alertmanager sends a webhook notification for an alert group.
2. The relay looks up Alertmanager's `groupKey` (a stable identifier for that
   group) in its store.
3. First time seeing that group: post a new Slack message, remember the
   thread's timestamp.
4. Every later notification for the same group, whether more alerts joined
   the group or it resolved, gets posted as a reply into that thread.
5. Resolved threads are pruned from the store after a configurable retention
   window (default 72h) so it doesn't grow forever.

## Setup

### 1. Create a Slack app

1. Go to [api.slack.com/apps](https://api.slack.com/apps) and create a new
   app.
2. Under **OAuth & Permissions**, add the `chat:write` bot token scope.
3. Install the app to your workspace and copy the **Bot User OAuth Token**
   (`xoxb-...`).
4. Invite the bot to the channel you want alerts posted to
   (`/invite @your-bot-name`).

### 2. Run the relay

```bash
export SLACK_BOT_TOKEN=xoxb-your-token
export SLACK_DEFAULT_CHANNEL=C0123456789   # channel ID, not the #name
export WEBHOOK_AUTH_TOKEN=some-shared-secret   # optional, recommended if exposed publicly

go run .
# or: docker build -t alertmanager-slack-threader . && docker run ...
```

### 3. Point Alertmanager at it

```yaml
receivers:
  - name: slack-threader
    webhook_configs:
      - url: http://alertmanager-slack-threader:8080/webhook
        send_resolved: true
        http_config:
          authorization:
            credentials: some-shared-secret   # matches WEBHOOK_AUTH_TOKEN
```

`send_resolved: true` is required, without it Alertmanager never tells the
relay a group resolved, so its thread would never get an update.

## Configuration

| Env var | Required | Default | Description |
|---|---|---|---|
| `SLACK_BOT_TOKEN` | yes | | Bot token from your Slack app |
| `SLACK_DEFAULT_CHANNEL` | yes | | Channel ID to post into |
| `LISTEN_ADDR` | no | `:8080` | HTTP listen address |
| `STORE_PATH` | no | `./data/threads.json` | Where the groupKey to thread mapping is persisted |
| `WEBHOOK_AUTH_TOKEN` | no | (disabled) | If set, incoming webhooks must send `Authorization: Bearer <token>` |
| `RESOLVED_RETENTION` | no | `72h` | How long to keep resolved thread mappings before pruning |

## Development

```bash
go build ./...
go vet ./...
go test ./... -race -cover
```

See [DEVLOG.md](./DEVLOG.md) for the design decisions behind the store
implementation, threading key choice, and auth model.

## License

[Apache-2.0](./LICENSE)
