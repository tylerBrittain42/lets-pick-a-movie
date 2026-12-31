# Plan: CI/CD and running on the VPS

**Priority: current focus** (set 2026-12-21). Request IDs (`plan_http_refactor.md` 5.6-5.9) are parked
until D6; they're more useful once there are real logs to filter.

Goal: merge to `main` → tests pass → image is built → the VPS runs it, with no manual steps,
and a bad deploy can be rolled back.

The rule for this plan: **do it by hand once, then automate it.** A pipeline is only a script of
steps you already understand, and it's much easier to debug when you've seen each step work.

    PR → CI (checks) → merge → build image → registry → VPS pulls → migrate → restart → health check

**Where to spend the time:** D1-D5 are the base, and the CI/CD parts are familiar ground, so keep them
small and move on. D6-D9 (observability, Terraform, Kubernetes, incidents) are the new material: go slowly there.

---

## Where things stand (2026-12-21)

- `.github/workflows/test.yml` runs `go test ./...` on PRs. Nothing runs on `main` after a merge.
- `main` has no branch protection, so a PR with failing tests can be merged.
- No Dockerfile, no `/healthz`, no deploy. Migrations are goose, run by hand through `reset_db.sh`.
- `main.go` exits if `.env` is missing, so the app can't start in a container yet.
- The repo is **public**: anything committed or printed in an Actions log is readable by anyone.

## D1: Make CI a real gate

- [x] **D1.1** Add checks: `go vet`, a `gofmt` check, `go test -race`, `go build`.
      Which of these can fail while the others pass?
- [x] **D1.2** Generated code check: regenerate templ and sqlc output in CI and fail if the
      result differs from what's committed. (Look up `git diff --exit-code`.)
- [x] **D1.2a** Map CI dependencies.
  - Draw how `templ` and `sqlc` turn templates, SQL queries, and the schema into Go files.
    Show where the build uses those files.
  - Draw what each PR job needs. Show which jobs can run in parallel.
    Mark which steps share a checkout and which checks must pass before merge.
  - Sketch the graph with the generated files left out of Git. Identify which jobs
    must wait for generation and how they get the generated files.
  - Check your graph. Explain the difference between a job that needs another job's
    output and two jobs that must both pass before merge.
- [ ] **D1.3** Vulnerability scan: `govulncheck`. Should a finding block a merge or only warn?
- [ ] **D1.4** Read the Go version from `go.mod` instead of repeating it (`setup-go` docs, `go-version-file`).
- [ ] **D1.5** Also run on pushes to `main`. Why, if the PR already passed?
- [ ] **D1.6** Protect `main`: require the check to pass (GitHub docs: "rulesets").
- [ ] **D1.7** Give the workflow the least access it needs (`permissions:` key).
- [ ] Check: open a PR with a deliberately failing test. The merge button should be blocked.

## D2: Make the app deployable

- [ ] **D2.1** Start without a `.env` file (details in `plan_http_refactor.md` 9.6).
- [ ] **D2.2** `/healthz`. Decide what "healthy" means: the process is up, or the DB answers too?
      (Search "liveness vs readiness".) If it pings the DB, which ctx does the ping get?
- [ ] **D2.3** Dockerfile: `plan_http_refactor.md` **Step 9**, all of it. Still the reference for this part.
- [ ] **D2.4** Build version in the binary: log the git commit at startup (`debug.ReadBuildInfo`, or `-ldflags -X`).
      You'll want it the first time you ask "is my change actually live?"
- [ ] Check: Step 9's own check, on your machine.

## D3: Prepare the VPS

Keep notes of every command you run; they become the runbook in D7.

The server (Ubuntu) already runs Caddy for a blog, so this is a **check and fill the gaps** step, not a fresh setup.
Don't break the blog. This app gets its own subdomain: `movies.<domain>` next to `blog.<domain>`.

- [ ] **D3.0 Take stock:** RAM, disk and Ubuntu version; what's listening on which port (`ss -tlnp`);
      whether Caddy runs on the host or in a container; a copy of the current Caddyfile.
- [ ] **D3.1 SSH:** key-only login, no root login, a normal user with `sudo`.
      ⚠️ Keep a second session open while changing `sshd_config`, so a mistake can't lock you out.
- [ ] **D3.2 Firewall:** allow only 22, 80, 443. ⚠️ Ports published by Docker **bypass `ufw`**.
      Read Docker's "Packet filtering and firewalls" page, and think about which address the app should bind to.
- [ ] **D3.3 Updates:** automatic security updates (`unattended-upgrades`).
- [ ] **D3.4 Deploy user:** separate from your own account. Note: membership of the `docker` group
      is effectively root. What does that mean if the deploy key leaks?
- [ ] **D3.5 Docker + Compose:** a compose file describing the app, its volume, its env file and a restart policy.
- [ ] **D3.6 Subdomain + HTTPS:** a DNS record for `movies` (by hand is fine, or do D7.2 now as a first taste of Terraform), then a second site block in the existing Caddyfile.
      Use `caddy validate`, then **reload** rather than restart. What's the difference for the blog's visitors?
- [ ] **D3.6b How Caddy reaches the app:** Caddy on the host → publish the app's port on `127.0.0.1` only.
      Caddy in a container → a shared Docker network. Why doesn't `localhost` work in the second case?
- [ ] **D3.6c Sibling subdomains and cookies** (for when sessions are built): what does setting `Domain` on a cookie
      do across `movies.` and `blog.`? (Look up "host-only cookies" and the `__Host-` prefix.)
- [ ] **D3.7 Not open to the public yet:** put basic auth on the proxy until login, sessions and CSRF
      (`plan_http_refactor.md` Step 6) are done.
- [ ] Check: from another machine, the blog and `movies.<domain>` both load over HTTPS, and the app's own port doesn't answer.

## D4: First deploy, by hand, then automated

- [ ] **D4.1 Registry:** push an image to GHCR (GitHub's registry) by hand, then pull and run it on the VPS.
- [ ] **D4.2 Tags:** tag images with the commit SHA. What goes wrong if you only ever use `latest`?
- [ ] **D4.3 Migrations:** decide when goose runs: a deploy step before the restart, or at app startup
      (goose also works as a library). What happens if the migration succeeds but the new version won't start?
- [ ] **D4.4 Backup before migrating:** copy the DB first. Why is a plain `cp` of a live SQLite file risky?
      (Look up `.backup` and `VACUUM INTO`.) Never run `reset_db.sh --hard` on the server.
- [ ] **D4.5 Script it:** put the by-hand steps in a deploy script on the VPS: pull, back up, migrate, restart, health check.
- [ ] **D4.6 Workflow:** on push to `main`: test → build + push image → SSH in and run the script.
      Look up `needs:`, GitHub **environments**, `concurrency:`, and pinning the server's SSH host key.
- [ ] **D4.7 Secrets:** deploy key in GitHub environment secrets, app config in a file on the VPS.
      Don't use a self-hosted runner: on a public repo, a stranger's PR could run code on your server.
- [ ] **D4.8 Rollback:** redeploy an older SHA. Practise it before you need it. What about a migration you can't undo?
- [ ] Check: merge a visible change and see it live. Then deploy a version that fails its health check:
      does the workflow go red, and what are users seeing?

## D5: Backups

- [ ] **D5.1** Scheduled backups copied **off the VPS** (cron or a systemd timer; or look at Litestream).
- [ ] **D5.2** Restore one into a fresh container. An untested backup doesn't count.

## D6: Observability

- [ ] **D6.1** An uptime check from outside the VPS that alerts you. An old Pi at home can do this: Uptime Kuma if it
      copes, or a small Go checker you write yourself (look up `GOARCH`/`GOARM` for cross-compiling).
- [ ] **D6.2** Docker log rotation, so logs can't fill the disk.
- [ ] **D6.3** Go back to request IDs (`plan_http_refactor.md` 5.6-5.9) and use them on real logs.
- [ ] **D6.4 Metrics:** a `/metrics` endpoint (`prometheus/client_golang`) with request count, errors and
      duration (search "RED method"). Why is putting the raw URL path in a label a problem? (Look up "cardinality".)
      Keep `/metrics` off the public internet.
- [ ] **D6.5 Dashboard:** Prometheus + Grafana. Why look at p95/p99 and not the average?
- [ ] **D6.6 SLO:** pick one SLI and a target, and work out the error budget
      (Google's SRE Book, free online: "Service Level Objectives").
- [ ] **D6.7 Alert on the SLO**, not on CPU. What would you do when it fires? If nothing, should it exist?
- [ ] (Optional) Traces with OpenTelemetry.
- [ ] Check: cause errors on purpose. Does the alert fire, and can you get from alert to dashboard to log line?

## D7: Infrastructure as code

- [ ] **D7.1** Runbook: deploy, roll back, restore, rebuild the server from nothing.
- [ ] **D7.2 Terraform basics, on DNS** (can be done as early as D3.6): resources, state, plan/apply.
      Needs a DNS host with a Terraform provider (Cloudflare has one). If DNS has to move, copy **every** existing
      record first, or the blog and any email go down. Then bring the existing records in with `import`:
      what does `plan` show if your code doesn't match reality?
- [ ] **D7.3 State:** where does it live, and why must it never be committed here? (Look up "remote backend" and "locking".)
- [ ] **D7.4 Drift:** change something by hand in the provider's console, then run `plan`. What does it want to do?
- [ ] **D7.5 A small AWS environment:** VPC, subnet, security group, IAM role, one instance; pull repeated parts
      into a module. ⚠️ Set a billing alert first, and `terraform destroy` when done.
- [ ] **D7.6** `terraform plan` on PRs. How does the workflow log in without a stored key? (Look up "GitHub OIDC AWS".)
- [ ] **D7.7 Rebuild from nothing:** create a throwaway server with Terraform (in AWS, or a provider like Hetzner or
      DigitalOcean), set it up with cloud-init or Ansible, restore a backup from D5, and get the app running.
      Then destroy it. If this works smoothly, moving off the hand-made VPS becomes a real option.

## D8: Kubernetes

The app doesn't need it; this step is for learning. It runs on k3s at home, and the VPS
stays the live site. Hardware: a ThinkPad T490 as the first node. Extra nodes come later: VMs on the T490,
or the two old Raspberry Pis if they're new enough.

- [ ] **D8.0a Laptop:** back up anything on it, install Ubuntu Server, set up SSH keys, give it a fixed address on the
      home network, and stop it sleeping when the lid closes (`logind.conf`).
- [ ] **D8.0b k3s:** install a single node from the k3s quick start, then use `kubectl` from your main machine.
      What's in the kubeconfig file, and why treat it like a password?
- [ ] **D8.0c Practice app:** run a small public image (such as `traefik/whoami`) first. This needs nothing from D1-D7,
      so it can start any time. D8.1 and D8.2 can be practised on it too.
- [ ] **D8.1 Read:** pod, deployment, service, ingress. Which part of your compose file does each one replace?
- [ ] **D8.2** Write the manifests by hand before trying Helm. Config in a ConfigMap, secrets in a Secret.
- [ ] **D8.3 Probes:** connect `/healthz` to liveness and readiness. What happens if liveness checks the DB
      and the DB goes down?
- [ ] **D8.4 Resources:** set requests and limits, then set memory too low on purpose. How do you tell it was OOM-killed?
- [ ] **D8.5 SQLite:** it's one file on one volume. What happens with 2 replicas, or during a rolling update?
      Decide: stay at 1 replica (look up the `Recreate` strategy), or move to Postgres.
- [ ] **D8.6 Shutdown:** delete a pod during a slow request. Does your graceful shutdown finish in time?
      (`terminationGracePeriodSeconds`)
- [ ] **D8.7 Deploy from the pipeline**, then roll back with `kubectl rollout`. GitHub can't reach a cluster on a home
      network. Don't open the Kubernetes API to the internet; compare a private network (Tailscale) with
      GitOps, where the cluster pulls its own changes (Argo CD or Flux).
- [ ] **D8.8 Add a second node:** a VM on the T490 (look up KVM/libvirt or Multipass) always works.
- [ ] (Optional) **D8.8b A Pi as a node,** if it has a 64-bit CPU and OS and at least 1 GB of RAM. It's ARM and the T490 is x86:
      what happens when an x86-only image lands on it? (Look up multi-arch builds with `docker buildx`, and `nodeSelector`.)
- [ ] **D8.9 Lose a node:** power off the second node. How long until its pods move, and why so long? What if the pod had a local volume?
- [ ] Check: get a pod into `CrashLoopBackOff` three different ways, and find each cause using only `kubectl`.

## D9: Break it and write it up

- [ ] **D9.1** Break things on purpose, one at a time: full disk, bad migration, expired certificate, wrong DNS record,
      killed process. Say your debugging steps out loud as you go.
- [ ] **D9.2** Useful tools to get comfortable with: `ss`, `dig`, `curl -v`, `journalctl`, `lsof`, `strace`, `openssl s_client`.
- [ ] **D9.3** Trace one `curl https://...` request from DNS to your handler and back, and explain every hop.
- [ ] **D9.4** Write a short blameless postmortem for one failure: timeline, impact, cause, follow-ups.
- [ ] **D9.5** A README with an architecture diagram, the decisions you made and why, and a link to the postmortem.

## Later

- Staging environment, zero-downtime deploys, image scanning and signing, Helm.
