# Capstone Projects 🏁

> **The pitch:** The victory lap. These aren't exercises — they're portfolio pieces, interview stories, and possibly future open-source projects. Everything you built in the modules was training. This is the game.

---

## ⚠️ The ADHD Rules of Capstone Club

Capstones are where ambitious people with ADHD go to accumulate seven half-finished repos. Not you. Not this time. The rules:

1. **Pick ONE.** Not three. One. The picker below helps. (You can do another after — "after" means "after one is DONE.")
2. **Define "done" before you start** — steal the ✅ Ship Checklist at the bottom, cut it down, write YOUR definition at the top of the project's README on day one. Done is a decision, not a feeling.
3. **Work in the same 25-minute quests** as always. A capstone is just 30–60 quests wearing a trenchcoat.
4. **Keep a `LOG.md`** — one line per session: date + what you did + what's next. This file is your re-entry ritual: vanish for three weeks, read the last line, resume in 90 seconds. It's also proof of momentum on bad days.
5. **Ship at 80%.** A deployed, documented, slightly-imperfect project beats a flawless one that lives only in your head. You can always ship v2.

---

## 🎯 Pick Your Fighter

**Answer one question: what sounded the most fun while you were doing the modules?**

| If you loved... | Build this | Size |
|---|---|---|
| The CLI module (05) | 🥉 Log Aggregator | ~2 weeks of sessions |
| Proxies & networking (06) | 🥉 API Gateway | ~2 weeks |
| Docker puppeteering (09) | 🥈 Container Registry | ~3–4 weeks |
| Controllers (11) | 🥈 Deployment Controller | ~3–4 weeks |
| The operator boss (12) | 🥇 Database Operator | ~6–8 weeks |
| The mesh summit (15) | 🥇 Service Mesh Control Plane | ~6–8 weeks |
| Watching things converge | 🥇 GitOps Controller | ~6–8 weeks |

🥉 = confidence builder · 🥈 = solid portfolio piece · 🥇 = "tell me about a project you're proud of" annihilator

**Rule of thumb:** if this is your first capstone, take a 🥉 or 🥈. A finished bronze beats an abandoned gold — and finishing one funds the motivation for the next.

---

## 🥉 Bronze Tier (~2 weeks of sessions each)

### 1. Multi-Service Log Aggregator
**Remixes:** 05, 06, 07, 08 · *your Module 09 log-streaming side quest grows up*

Collect logs from files/HTTP/stdin, parse JSON + plaintext, store in SQLite/Postgres, query via a CLI (`logs search --level=error --since=1h`), plus live `tail -f` mode.

**First quest (do it today, 25 min):** repo + `cmd/` skeleton + read one log file and print parsed lines. That's it. You've started.

### 2. Configuration Management Tool (mini-Ansible)
**Remixes:** 05, 07 · *the process-runner module, weaponized*

YAML playbooks ("ensure this file exists," "run this command"), executed over SSH, idempotently — running twice changes nothing the second time (you learned that word in Module 11 😉).

**First quest:** parse a 2-task YAML playbook and execute both tasks locally.

### 3. API Gateway
**Remixes:** 03, 06, 13 · *your reverse-proxy boss fight + rate limiting + metrics*

Reverse proxy with API-key auth, per-client rate limiting (token bucket — Module 03 side quest, avenged), request logging, and a Grafana dashboard of live traffic.

**First quest:** proxy one route to one backend and log each request's duration.

---

## 🥈 Silver Tier (~3–4 weeks each)

### 4. Container Registry
**Remixes:** 06, 08, 09

Implement enough of the Docker Registry HTTP API v2 that **real `docker push` and `docker pull` work against your server.** Blob storage on disk, manifest handling, basic auth. The moment docker CLI accepts your registry as legitimate is a top-5 curriculum high.

**First quest:** implement `GET /v2/` (the version check — it's ~5 lines) and watch `docker login localhost:5000` talk to your code.

### 5. Kubernetes Deployment Controller
**Remixes:** 10, 11, 13

A controller implementing canary deployments: annotation on a Deployment → your controller creates the canary at 10%, watches error metrics from Prometheus (13!), auto-promotes or auto-rolls-back. This is a real product category (Argo Rollouts / Flagger) in miniature.

**First quest:** controller that just logs when it sees the canary annotation. (Sound familiar? Module 11 Quick Win. Everything is remixes.)

### 6. Secret Management System
**Remixes:** 02, 06, 08, 10

A baby Vault: encrypted-at-rest storage (`crypto/aes` — the one genuinely new topic, enjoy it), token-based access policies, audit log of every read, CLI + HTTP API, K8s integration as a stretch.

**First quest:** encrypt-then-decrypt one secret in a round-trip unit test (Module 04 habits!).

---

## 🥇 Gold Tier (~6–8 weeks each — season-length campaigns)

### 7. Database Operator
**Remixes:** 08, 10, 11, 12, 13 — the full Part 3 gauntlet

A Redis or PostgreSQL operator: `kind: RedisCluster` with replicas + version in spec; the operator provisions StatefulSets, configures replication, handles failover, takes scheduled backups, exposes metrics. This is the project that gets replies on job applications.

**First quest:** kubebuilder scaffold + a CRD that creates one bare Redis pod. (Literally Module 12 Quest 3 with `image: redis`.)

### 8. Service Mesh Control Plane
**Remixes:** 06, 10, 11, 15

Grow your Module 15 boss fight into a K8s-native mesh: control plane watches Services/Endpoints via informers, pushes xDS to sidecars, adds mTLS between proxies, traffic-split API, topology dashboard.

**First quest:** re-run your meshlet boss fight and write `LOG.md` line 1: "it still works; next: K8s informer feed."

### 9. GitOps Controller
**Remixes:** 05, 07, 10, 11

A baby ArgoCD: poll/webhook a git repo, apply manifests to the cluster, detect drift (someone kubectl-edited behind git's back → your controller reverts it — the Module 11 self-healing demo, at repo scale), status dashboard.

**First quest:** clone a repo with `os/exec` + `kubectl apply` its manifests dir. Ugly is fine; that's the walking skeleton.

---

## 🗂️ Project Skeleton (steal this)

```
my-project/
├── cmd/myproject/main.go     # tiny main (Module 02 Quest 7 lives on)
├── internal/                 # the real code
├── deployments/              # Dockerfile, k8s manifests
├── docs/design.md            # one page: what & why
├── LOG.md                    # ⭐ your session log — the ADHD lifeline
├── Makefile                  # make run / test / docker
└── README.md                 # with your Definition of Done at the top
```

---

## ✅ The Ship Checklist (cut this down, then finish it)

**Core (non-negotiable):**
- [ ] Does the thing its README says it does
- [ ] Tests for the scary parts (not 100% — the *scary* parts)
- [ ] `make run` works on a fresh clone
- [ ] README: what it is, one GIF/screenshot, how to run it

**Professional polish (pick 2–3, skip the rest guilt-free):**
- [ ] Prometheus metrics + a dashboard screenshot
- [ ] Dockerfile + K8s manifests
- [ ] Graceful shutdown (Module 07 says hi)
- [ ] A design.md explaining one interesting decision
- [ ] Demo video (2 min, screen recording, no editing needed)

**Then SHIP:** push it, pin it on your GitHub profile, post it somewhere (r/golang loves this stuff), and put it on your CV. Done means *visible*.

---

## 😵 Stuck mid-capstone? (it will happen — here's the protocol)

1. **Bored, not blocked?** Shrink the scope. Cut a feature. Shipping smaller ≠ failing; it's what real teams do every sprint.
2. **Blocked on a bug?** Timebox 3 focused sessions. Still stuck? Post a minimal repro on Stack Overflow or Gophers Slack — and work on a different quest while you wait. Motion beats perfection.
3. **Vanished for a month?** Normal. Read `LOG.md`, run the app, fix whatever tiny thing broke, write a new log line. You're back. No restart, no penance, no starting a "fresh better version." **Finish the one you have.**

---

## 🎓 After You Ship

- **Contribute to the real thing** you just cloned in miniature — you now understand kubernetes/argo/vault issues labeled `good-first-issue` better than most applicants
- **Write the blog post** — "I built a mini X in Go" posts do numbers, and hiring managers read them
- **Do another capstone** — you're now allowed a second one. You finished. That was always the whole trick.

---

**You made it through the entire roadmap. Seriously — respect. Now go pick your fighter and write `LOG.md` line one today. 🏁**
