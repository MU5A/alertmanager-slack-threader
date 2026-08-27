# Dev log

## 2026-08-27, start

Source pain point: Alertmanager's Slack integration posts every alert and
every resolution as a brand new top-level message. In any moderately busy
channel this makes the channel unreadable within a day. Two long-open issues
document this with real demand and zero movement:

- https://github.com/prometheus/alertmanager/issues/3221 (open since Jan 2023,
  includes a working proof-of-concept from a Nubank engineer that got no
  maintainer response for 4 months)
- https://github.com/prometheus/alertmanager/issues/2165 (duplicate, open
  since 2020)

Decision: build a small standalone relay rather than trying to patch
Alertmanager itself. Alertmanager already supports arbitrary webhook
receivers (`webhook_configs`), so the clean integration point is: Alertmanager
-> this service -> Slack, no fork of Alertmanager needed, no upstream review
cycle to publish something useful quickly.

### Threading key

Alertmanager's webhook payload includes `groupKey`, a string that uniquely
identifies an alert group for a given route/receiver. That's the natural key
to thread on: same `groupKey` firing again = reply in the existing thread
instead of posting new.

### Store

Went with a simple JSON-file-backed store behind a `Store` interface rather
than pulling in SQLite/Redis for a v1. Reasoning: the data is small
(groupKey -> Slack thread pointer), doesn't need to survive high write
concurrency, and a file store is trivial to test and trivial for someone to
run without extra infra. The interface is there specifically so a
Redis/SQLite backend can be swapped in later without touching the handler
code, wrote it that way from the start rather than "refactor later."

### Slack client

Using `github.com/slack-go/slack` rather than hand-rolling `chat.postMessage`
calls. It's the de facto standard Go Slack SDK, MIT licensed, handles
rate-limit backoff and API error shapes correctly, better than reinventing
that.

### Auth

Alertmanager doesn't sign outgoing webhooks. Added an optional shared-secret
bearer token check (`WEBHOOK_AUTH_TOKEN` env var) so this isn't wide open if
someone exposes the endpoint publicly. Off by default so local testing is
frictionless, but the README calls out that production deployments should set
it.
