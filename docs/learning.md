# Learning notes

## Infrastructure

Tyler already knows CI/CD. Work through D1–D5 of the [DevOps plan](plan_devops.md)
quickly, doing each step manually once before automating it. Spend more time
on observability, Terraform, Kubernetes, cloud fundamentals, and diagnosing
Linux and networking issues. Ask what evidence would distinguish likely causes.

For D3, the Ubuntu VPS already runs Caddy. Keep the existing blog working
while adding a separate movie subdomain. Confirm RAM, DNS management, and
whether Caddy runs on the host or in a container before planning changes.
For D8, check the available laptop and Raspberry Pi hardware before sizing k3s.

## Go context and shutdown

Tyler practiced cooperative cancellation, signal handling, graceful HTTP
shutdown with an independent timeout, and race detection in step 4 of the
[HTTP refactor](plan_http_refactor.md). Revisit these by asking Tyler to
predict what happens when a request is canceled or a process receives SIGTERM.

Briefly flag context decisions as they arise in database calls, rendering,
outbound requests, startup checks, long loops, and goroutines. Ask what
would keep running if the caller went away. Watch for dropped contexts.

Still to explore are `t.Context()` in step 7 and `slog.InfoContext`.
Ask before recreating the missing `learn_later.md` study list.
