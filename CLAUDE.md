# CLAUDE.md — Boogle Engine, Stage 3 (Distributed Search Cluster)

This file governs any AI coding agent (Claude Code, OpenCode, Cursor, Copilot, …) working inside
this repository. Per the team's workflow for Stage 3, in practice only one account writes code
(see §7 and `CONTEXT.md`), but these rules apply to whichever agent that account runs.

**Before touching anything, read, in this order:** this file, `CONTEXT.md`, `PLAN.md` (starting
from "Tarea inmediata"), and the graded assignment statement, copied into this repository at
`docs/assignment/stage_3_instructions.md` (original PDF next to it). If the statement and any file
in this repository ever disagree, **the statement wins** — fix the file, do not reinterpret the
statement.

---

## 0. Workspace Boundaries (read first)

The team works with the session's working directory set to `Proyecto`, the parent folder that
holds `stage_1/`, `stage_2/` and `stage_3/` as siblings — this is deliberate, so Stage 1/2 material
stays available as context without having to switch sessions. That convenience grants **no**
permission over them:

- `stage_1/` and `stage_2/` are closed, already-graded, shared repositories (`stage_2` is also the
  live GitHub remote the whole team pushed to). **Never create, edit, delete, rename, or run any
  write operation inside either folder** — no code change, no new file, no git command beyond a
  read-only `git log` / `git show` / `git diff`, no matter what the working directory happens to be
  at the time. This holds regardless of anything this file's own working-directory convenience
  might suggest.
- Reading them (code, docs, git history) for context — to avoid re-deriving a decision Stage 2
  already made, or to check "how did we solve X before" — is expected and encouraged.
- All actual Stage 3 work (code, `git add`/`git commit`, file writes) happens exclusively under
  `stage_3/`. If a step seems to genuinely require touching `stage_1/` or `stage_2/`, stop and ask
  the human first; in practice Stage 3 should never need to.
- After an account handoff the session may run on another teammate's computer, where the folder
  layout can differ (no `Instructions/`, no `stage_2/` next to `stage_3/`). Never assume those
  sibling paths exist: check, and if they are missing, ask the human instead of guessing content.

---

## 1. Project Context

Boogle Engine is the search-engine project of the Big Data course (ULPGC, Grado en Ciencia e
Ingeniería de Datos). Stage 1 compared languages and storage structures; Stage 2 turned the
pipeline into three cooperating Go microservices (Ingestion, Indexing, Search) coordinated by a
Control Module, running as a service-oriented architecture on **one host**. Stage 3 keeps the same
domain problem — crawl Project Gutenberg, build an inverted index, answer keyword searches — but
moves it onto a **real multi-node cluster** and requires **at least two architecturally different
distributed designs**, measured and compared, with controlled node failures injected into each,
and ends with a **recommendation of one design** backed by those measurements.

**Goal — the yardstick for every decision:** deliver everything the statement asks for,
demonstrated with traceable evidence, to obtain the **maximum possible grade**. The grade is five
blocks of 20 %:
1. Architecture, fault tolerance and video demonstration (replicated services, interchangeable
   workers, routing, coordination, state protection, an observable lab demo).
2. Implementation and code quality (modularity, readable code, reproducible configuration and
   deployment).
3. Written report (clarity, completeness, traceable evidence, accurate diagrams).
4. Scalability, performance and fault tolerance experiments (comparable benchmarks, controlled
   fault tests, integrity checks, a choice supported by measurements).
5. Individual oral defense (each student, 4 minutes).

The statement says explicitly that **no product or example architecture earns credit by itself**:
what is graded is demonstrated behavior and the quality of the comparison. Consequences for the
agent: prefer the simplest technology that lets a requirement be demonstrated and measured over an
impressive one that is hard to evidence; do not add features nobody grades (no UI, no extras
beyond §3.2); and when a choice is unclear, pick the option that makes a §3.2 requirement easier to
prove with evidence.

**What must NOT be reinvented:** the hexagonal (ports & adapters) layout, the domain model
(`internal/models`, `internal/indexer`), the idempotent HTTP contracts, and the responsibilities of
the services (crawl, index, search, coordinate). Stage 3 is an extension of Stage 2, not a rewrite. Everything that only worked
because "it was all on one machine" is what changes (shared local folders, in-process mutexes,
file locks, Compose DNS names, a single `mongod`) — see `docs/architecture.md` once it exists, and
the Stage 2 equivalent at `../stage_2/docs/replicas_and_threads.md` and
`../stage_2/docs/report/report.tex` (§"From the measurements to the Stage 3 evolution") for the
specific list the team already produced.

**Execution environment:** a real cluster of physical machines on the same network — lab
computers or the team's own laptops, **not** a simulation on one host. At least 4–5 distinct nodes
are needed so that losing 2–3 of them during a chaos test still leaves a meaningful surviving
topology (this 4–5 figure is the team's recommendation, not a number in the statement; the
statement only requires the 2–3-node scenario "where the topology leaves enough surviving nodes"
and a justification when it cannot be run). Several containers on one computer never count as
"distinct physical hosts" (assignment §2.1). University Wi-Fi (eduroam) frequently blocks peer-to-peer traffic between student devices;
verify real connectivity between candidate machines in Phase 0 before assuming it works, and prefer
a wired lab network or a dedicated router if it does not.

**Available hardware:**
- **About 5 lab computers, only during the Wednesday lab sessions.** The statement ties the graded
  evidence to them ("lab deployment", "deploy each design on the lab machines", "a laboratory
  demonstration using the assigned hardware"), so official benchmark runs, chaos tests and the video
  happen there. Lab time is scarce: every Wednesday must arrive with scripts already rehearsed.
  They dual-boot Windows or Linux; **the team always boots Linux** there (`DECISIONS.md` #6), so
  the official environment is native Docker Engine on Linux.
- **Assume lab disks are wiped on every reboot** (`DECISIONS.md` #9; on 2026-11-18 one machine
  kept its disk through a power cycle, a single observation). Design for it: every Wednesday
  starts from an empty cluster, so each design must come up from prebuilt images with one script;
  loading the base corpus counts against lab time; every run exports its `results/<run_id>/` off
  the lab machine as soon as it ends; nothing that must survive a session (corpus mirror, results,
  configuration not in the repo) ever lives only on a lab machine. An "empty replacement node"
  is a different fault type from a process stop or a network disconnect; since a reboot may keep
  the disk, the node is emptied on purpose for that fault.
- **The lab network is one-way for the laptop** (2026-11-18, `docs/cluster/inventory.md`): lab
  machines reach the laptop (bundle, mirror, uploads), but the laptop cannot open connections
  into the lab network. Anything that must leave the lab is sent by the lab machines; anything
  that must call the cluster (load generator, chaos scripts) runs on a lab machine or is reached
  from one.
- **The corpus mirror** that crawlers download from during benchmarks runs on the sixth lab
  computer, next to the load generator, never on a cluster node, and is never fault-injected
  (`DECISIONS.md` #8, #22). Until that is set up, the laptop serves it. Automated
  downloads from Gutenberg go to the official mirror `gutenberg.pglaf.org`, never to
  `www.gutenberg.org` (robot policy; `DECISIONS.md` #8); see `corpus/README.md`.
- **The five team laptops (all Windows with Docker Desktop)** are for development and for
  rehearsing the multi-host deployment between Wednesdays. The load generator (k6) and the chaos
  scripts run on a sixth lab computer instead, which runs no service and is never fault-injected
  (`DECISIONS.md` #22): a laptop on eduroam cannot reach the cluster.

**Windows + Docker Desktop constraints the code and deployment must respect:** containers run
inside a WSL2 VM, so a container's own IP is not reachable from other machines. Cross-host traffic
goes through **ports published on the host's LAN IP**; every service must register in discovery
with the host's LAN IP and published port (configurable), never its container IP; do not depend on
Docker Swarm overlay networks between Windows hosts; open the published ports in the Windows
firewall. Shell scripts must work from Git Bash, and PowerShell redirections must write UTF-8 (the
Stage 2 benchmark protocol already hit the UTF-16 problem).

**Rehearse on Windows, measure on Linux:** every script and deployment configuration must run
unchanged on both the Windows laptops (Git Bash + Docker Desktop) and the Linux lab machines (bash +
Docker Engine). The address each service advertises is always passed in by configuration, never
derived from the environment. The lab machines checked on 2026-11-18 run Fedora Linux 44 with
Docker 29.6.2 and compose 5.3.1, usable without `sudo` (`docs/cluster/inventory.md`); re-check
each session, since the machines are shared.

**Two distributed designs (mandatory, must differ architecturally — not just in replica count):**
- **Design A — full local index copies:** every Search instance holds a complete copy of the
  inverted index; Indexing publishes new versions and a publication mechanism distributes them.
  Decided in `DECISIONS.md` #25:
  - indexers keep writing to MongoDB;
  - a `publish` task in the shared task list exports a versioned snapshot (index plus book
    catalog) to Garage;
  - each Search instance pulls, verifies and loads it, and serves `/search`, `/books/{id}` and
    `/search/filters` from memory;
  - readiness tolerates a bounded lag, and every response names its index version.
- **Design B — a partitioned/shared distributed index:** the index is split (and backed up) across
  cluster members instead of copied whole. Decided in `DECISIONS.md` #3 (MongoDB sharding, chosen
  over Hazelcast on 2026-12-02; architecture on 2026-12-03):
  - two shards, each a 3-member replica set: `rs0` is the replica set of #26, `rs1` runs on
    `pc-1415`, `pc-1416` and `pc-1427`;
  - each `postings_v<n>` is sharded on `{term: 1}` by range, split at one fixed term, with the
    balancer off;
  - a separate config server replica set, and one `mongos` on every machine;
  - search reads through `mongos` and is ready only while both shards can be read.

---

## 2. Code Rules: Language, Comments, Clean Code, SOLID

### 2.1 Language
- **Code** (identifiers, file/folder names, log messages, error strings, commit messages, PR
  descriptions, committed documentation such as `README.md`, `docs/`, `api/`, the final report):
  **strictly English**, continuing the Stage 2 convention.
- **Internal working documents** `CONTEXT.md`, `PLAN.md` (and its archive of closed phases,
  `docs/plan_archive.md`), `DECISIONS.md` and `docs/cluster/inventory.md`: **Spanish**, the
  team's working language — these are not graded deliverables, they exist so the five teammates
  (and whichever of them is chatting with the agent) can read them quickly. If this split is wrong, say so and it will be changed — it is a
  deliberate deviation from a generic "one language for everything" template, not an oversight.
- **Chat conversation:** whatever language the person at the keyboard uses. Do not switch an
  entire reply to English just because a file reference happens to be English.

### 2.2 Comments and Doc Comments
Carried over unchanged from Stage 2, because it already matches Go idiom:
- **No inline implementation comments, ever.** If code needs a comment to be understood, rewrite
  the code instead of explaining it.
- **Doc comments only on exported identifiers**, starting with the identifier's name, describing
  the contract (not the implementation). Internal/unexported code must be self-explanatory without
  doc comments.
- Do not add a doc comment to every function "just in case" — only exported ones need one.

### 2.3 Clean Code
- **Intention-revealing names**; no single-letter variables except conventional loop counters.
- Package names are lowercase nouns (`discovery`, `tasks`, `objectstore`); types are nouns
  (`LeaseStore`, `WorkerRole`); methods are verb phrases, one verb per concept project-wide
  (pick `fetch` or `get`, not both).
- Functions stay small (≈20 lines, lines ≈150 chars), do one thing, and either command or query —
  never both.
- Minimize arguments; no boolean "flag" arguments — split into two functions instead.
- Never return a `nil` slice/map for "no results": return an empty one.
- Positive conditionals (`if isReady()`, not `if !isNotReady()`).

### 2.4 SOLID, applied to this project's actual seams
Stage 3 adds real places where getting this wrong is expensive, because a wrong abstraction here
means touching every service to fix it later:

- **S — Single Responsibility.** Keep the split the hexagonal layout already enforces: a core
  package decides *what* to do; an adapter decides *how*. Example: `internal/mongodb` builds
  queries and manages the connection; it must never also format an HTTP response — that belongs to
  `internal/api/searchapi`.
- **O — Open/Closed.** No `switch backend { case "mongo": ...; case "hazelcast": ... }` inside a
  core package. Define a port (`type IndexBackend interface { ... }` in the core's `ports.go`),
  implement it once per technology in its own adapter package, and choose the implementation only
  at `cmd/<service>/main.go` wiring time. Adding Design B's backend must never require editing
  Design A's code, or vice versa.
- **L — Liskov Substitution.** Every implementation of a port must honor the same contract as the
  others. A Design B index backend that can silently return stale or partial results without
  signaling staleness, where the Design A backend never would, breaks substitutability — the port
  itself must expose a way to report staleness/version, not hide it.
- **I — Interface Segregation.** Prefer several small ports over one fat one. `PostingsWriter`,
  `LeaseStore` and `ServiceRegistry` are three different concerns; a component that only reads
  postings must not be forced to depend on lease or registry methods it never calls.
- **D — Dependency Inversion.** Cores depend only on interfaces declared in their own package;
  concrete technology lives in adapters (`internal/mongodb`, `internal/objectstore`,
  `internal/discovery`, `internal/tasks`) and is wired in `cmd/*/main.go`. Swapping a technology —
  another discovery backend, another object store — is a new adapter, never a core rewrite. This
  is the same principle Stage 2 already used (see `../stage_2/docs/architecture.md`, section "Code
  structure: hexagonal layout"); Stage 3 just adds more ports.

---

## 3. Specific Technical Requirements

### 3.1 Carried over from Stage 2 (do not re-derive, reuse)
- Go 1.22+, standard library first; a new external dependency needs a recorded rationale (commit
  or PR description), same bar as the MongoDB driver had.
- `gofmt -l .`, `go vet ./...`, `go test ./...` must pass before every commit.
- Idempotency on every state-changing endpoint; errors as values, wrapped with `fmt.Errorf("...:
  %w", err)`; never panic on a request path.
- The Stage 3 statement does not require microbenchmarks; its experiments are system-level (§4).
  If a microbenchmark is ever added to explain a result, it uses `testing.B` + `benchstat`, as in
  Stage 2 — but do not spend effort on them unless a §4 result needs explaining.

### 3.2 New, specific to Stage 3 — the graded checklist
Every bullet cites the section of the statement it comes from (§ numbers below refer to the
statement, not to this file). `docs/requirements_matrix.md` mirrors this list with the evidence for
each item. Nothing here is optional: the five "Required Work" items of the statement's
introduction are (1) ≥2 instances of each service on different nodes per design, (2)
interchangeable workers with a node-by-task record, (3) automatic discovery and readiness-based
routing, (4) a comparison under load with controlled node failures, checking availability and
integrity separately, and (5) **a recommended design with the evidence, limits and conditions that
would change the decision**.

**Architecture and coordination (§2, §3)**
- **Physical replication (§2.1):** ≥2 running instances of Crawling, Indexing and Search, each pair
  on **distinct physical computers**, in **each** compared design (different services may share a
  computer). Report actual hosts, worker identities, process replicas and internal thread counts
  separately — never conflate "more containers" with "more machines".
- **Service replica ≠ data replica (§2.1):** two copies of an index are not two processes able to
  answer queries. Account for both, and report them separately.
- **Per-service obligations (§2.1):** *Crawling* — explain how crawlers claim work, avoid duplicate
  downloads, and make completed documents reachable by indexers on other nodes. *Indexing* — which
  updates each indexer owns, how retries are handled, and when an index update is ready for search.
  *Search* — a gateway/load balancer selects only ready backends, and searches return the expected
  results for the published index state even when the relevant data lives on another node.
- **Interchangeable workers (§2.2):** every application worker must be able to ingest, index and
  search, and take on a different role **using the deployed software and its configuration
  mechanism, without source changes**. Keep a node-by-task matrix with evidence of an executed
  ingestion, indexing and search operation **for each worker**, each entry linked to a task/request
  ID and the node that performed it. Identify supporting infrastructure (gateway, discovery,
  coordination service, object store, database) **separately** from application workers.
- **Coordination and state (§2.3):** document how workers find work, claim it, report completion,
  and resume it after failure. An indexer may receive work only once the document is ready. A newly
  assigned worker reaches the document and index state it needs **without manual file copying**.
  For **each design**, document: document placement and durability, index placement and
  replication, the rule that decides when a search can see an update, and the components the
  cluster still depends on even when every application service is replicated.
- **Discovery, readiness and routing (§3.3):** new or replaced instances are discovered
  automatically; readiness reflects the instance's ability to serve the required index state, not
  just "process is up"; internal and health endpoints stay out of the public search API unless
  deliberately exposed and documented. Document the public API route, the internal service endpoint
  and any path translation the gateway performs. In **each design**, trace one instance joining,
  one unavailable instance leaving the routing pool, and a recovered instance serving again,
  recording health states, effective routing membership, backend request IDs and propagation time.

**Experiments (§4)**
- **Before measuring (§4.1):** write down the workload and the question the comparison answers
  (e.g. how a shared index affects query latency, memory use and update-to-visibility time).
- **Paired, comparable runs (§4.1):** same corpus, tokenizer, query set, expected results, resource
  budgets and load settings; comparable routing and cache policy unless they are the design change.
  List every unavoidable difference and its effect on the conclusions. **Check query equivalence
  against the same logical index state before comparing speed.** Matched baseline + ≥3 comparable
  scaling configurations; physical computers and service instances reported as separate axes, and
  process-only scaling labelled as such. Record hardware, network, runtimes, data placement and
  backup settings; warm-up, measurement window, concurrency and repetitions; keep raw results with
  run IDs.
- **Measurements (§4.2):** ingestion — successfully stored documents/s with an explicit completion
  point; indexing — documents, tokens or postings/s (same unit in paired runs); search — successful
  QPS, mean, p95 and max latency, errors and timeouts; **index freshness** — time from a completed
  update to correct results from the eligible backends; resource use — CPU, memory and relevant
  network per node, including the cost of data replicas and supporting processes; recovery —
  outage and recovery time, task takeover, data integrity.
- **Decision (§4.3):** results side by side with run IDs and units; recommend the design for the
  tested workload and say why, which trade-offs mattered, its limits, and what might change the
  decision. An inconclusive result is reported as inconclusive, with the experiment that would
  resolve it.

**Fault tolerance (§5)**
- **Before each fault:** healthy baseline, expected behavior, declared supported failure limit and a
  restoration procedure. Record which failure was actually induced (process stop vs. node
  disconnection).
- **Scenarios (§5.1), in each design:** 1 node (mandatory) while queries and ingestion/indexing are
  active; 2–3 nodes lost **concurrently** and kept down together during the measurement window
  (topology permitting; otherwise justify why not); restore a comparable baseline between
  independent runs, recording affected hosts, roles, fault timing and duration. Experiments beyond
  the declared tolerance are labelled **limit tests**.
- **Availability (§5.2):** send requests before, during and after the fault; record successes,
  failures, timeouts, retries, stale or incomplete responses, latency and any period with no
  service; correlate them with readiness changes, traffic redistribution and the worker that takes
  over; show when the recovered node can receive work again. A service that recovers after an
  outage did **not** remain continuously available.
- **Data integrity (§5.3):** track document IDs, expected contents or checksums, and index
  versions; reconcile work acknowledged before and during the fault with what survives and what
  exists after recovery; identify missing, duplicated or stale work; distinguish temporary
  inaccessibility from permanent loss; record how unacknowledged tasks were retried or resumed. Per
  design, state separately how many concurrent node losses were tested, which runs had no observed
  interruption, and which had no observed data loss — each claim linked to its logs.
- **End-to-end traceability:** every state-changing operation and every log line relevant to a
  chaos test or the node-by-task matrix carries a task/request ID **and** the node that handled it.
  Build this in from Phase 1; it cannot be retrofitted credibly. Done in Phase 1 (`DECISIONS.md`
  #19): attach IDs with `logctx.With(ctx, ...)` where a unit of work starts, and **always log with
  `slog.InfoContext`/`WarnContext`/`ErrorContext(ctx, ...)` when a `ctx` is in scope**; a plain
  `slog.Info` loses the IDs. Detached work keeps them with `context.WithoutCancel(ctx)`, never
  `context.Background()`.

**Deliverables (§6, §7)**
- **Repository (§6.2):** service source; **separate deployment configurations per design**; the
  actual scripts or commands that reproduce the workloads and the fault tests; the dataset or
  reproducible acquisition instructions; expected query results; raw logs and measurements; a
  mapping from run IDs to reported figures. `README.md`: prerequisites and versions, how to deploy
  each design on the lab machines, the configuration of the chosen tools, and the video link.
- **Report (§6.1, one PDF, uploaded by one member):** cover page (course, academic year, project
  title, group name, student names and IDs, repository URL); objectives and alternatives (what
  changed from Stage 2, designs deployed, decision addressed); deployment and coordination (diagrams
  of both designs, physical hosts and replicas, node-by-task matrix, data and index placement, task
  ownership, discovery and routing); experimental method (workload, configurations, controls,
  windows, failure scenarios, reproduction steps); results (tables/plots with run IDs, readiness and
  rerouting evidence, fault timelines, integrity checks, video timestamps); design choice
  (recommendation, evidence, trade-offs, limitations, remaining work). It links the repository and
  the video.
- **Video (§7.1):** 4–7 min (max 10), recorded in the lab on the assigned hardware, unlisted on
  YouTube, titled `[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`. Shows both deployments
  with instances on different hosts, a representative workload, discovery and healthy routing, a
  controlled node failure, the surviving instances' behavior and the recovery or data checks;
  narration or captions name the run shown.

---

## 4. Target Repository Structure (orientative)

This tree is a **starting proposal, not a contract**. It will change as the work advances: package
names, the split between `cmd/` binaries, and the per-design adapters depend on decisions still
open in `PLAN.md` (for instance where Design B's sharding code lives). Rules for changing it:
- A structural change that departs from this tree (new top-level folder, a package renamed or
  merged, a design-specific folder reorganised) is recorded as a one-line entry in `DECISIONS.md`
  and this tree is updated **in the same commit**, so the next account never works from a stale map.
- What is **not** orientative: the root-level coordination files (`CLAUDE.md`, `CONTEXT.md`,
  `PLAN.md`, `DECISIONS.md`), one folder per run under `results/`, and separate deployment
  configurations per design — the statement (§6.2) or the handoff protocol depend on them.

```
stage_3/
├── CLAUDE.md
├── CONTEXT.md
├── PLAN.md
├── DECISIONS.md
├── README.md
├── RUNBOOK.md                   # exact, copy-pasteable deploy/bench/chaos commands
├── api/                         # OpenAPI specs, carried over + extended
│   ├── ingestion/ ├── indexing/ └── search/
├── cmd/
│   ├── worker/                  # NEW: one binary, role(s) chosen by config/flags
│   ├── corpus/                  # corpus tool: select / fetch / verify / serve the mirror / expect
│   ├── control/                 # submits ingest tasks to the shared task list and watches them (DECISIONS #16)
│   └── runreport/               # on the laptop: one experiment block's results → timeline.csv, summary.md, resources.csv (DECISIONS #28)
├── internal/
│   ├── ingestion/ ├── indexing/ ├── search/ ├── control/      # cores, as in Stage 2
│   ├── tasks/                   # NEW: shared task queue, lease + fencing token
│   ├── discovery/ ├── consul/   # registration port + announcer; its Consul agent adapter (DECISIONS #18)
│   ├── health/                  # liveness and per-role readiness probes
│   ├── logctx/                  # task and request IDs carried in the context onto every log line (DECISIONS #19)
│   ├── objectstore/             # shared datalake adapter (S3 on Garage, DECISIONS #14); internal/datalake stays for tests
│   ├── mongodb/                 # datamart adapter, extended for replica set / sharding
│   ├── indexstore/              # Design B only: partitioned/distributed index adapter
│   ├── indexpublisher/          # Design A only: the publish task that exports versioned snapshots to Garage (DECISIONS #25)
│   ├── memindex/                # Design A only: index snapshot, its gob+gzip file, search and catalog ports served from memory (DECISIONS #25)
│   ├── crawler/ ├── indexer/ ├── models/                       # unchanged domain/adapters
│   ├── corpus/ ├── bookmirror/  # corpus manifest + selection; on-disk mirror and its HTTP server
│   ├── oracle/                  # expected query answers computed from the mirror, not the cluster (DECISIONS #23)
│   ├── runreport/               # parses k6, control, fault, gateway and sampler outputs; availability, scaling and resource summaries (DECISIONS #28)
│   └── api/<service>api/
├── deploy/
│   ├── design-a/ ├── design-b/  # compose/manifests specific to each design
│   ├── compose.infra.yml        # common base, one machine: MongoDB, Garage, Consul server, gateway (DECISIONS #20; storage replicated per #26)
│   ├── compose.worker.yml       # common base, every other machine: Consul client agent + worker (DECISIONS #20)
│   ├── compose.data.yml         # the MongoDB member of a `data` machine (DECISIONS #26)
│   ├── compose.loadgen.yml      # the sixth computer: book mirror, Consul client, control, sampler (DECISIONS #22)
│   ├── sampler/                 # per-machine and per-container resource sampler (DECISIONS #28)
│   ├── cluster/                 # cluster files: one line per machine (name, LAN IP, kind, roles); lab.hosts per lab session
│   ├── bundle/                  # nginx of the lab bundle server: serves dist/<ref>/, receives results into dist/incoming/ (DECISIONS #24)
│   ├── garage/                  # configuration of the shared book store (DECISIONS #14)
│   └── gateway/                 # search gateway image: nginx + consul-template (DECISIONS #18)
├── docs/
│   ├── analysis/                # A vs B tables and their CSV, generated by scripts/*.py from results/ (DECISIONS #29)
│   ├── assignment/              # copy of the graded statement (.md + original .pdf)
│   ├── architecture.md
│   ├── cluster/inventory.md     # real nodes: name, IP, CPU, RAM, OS, current role
│   ├── plan_archive.md          # detail of closed PLAN.md phases (Spanish)
│   ├── requirements_matrix.md   # requirement → evidence, owned by Auditoría
│   ├── report/                  # final PDF/LaTeX report
│   └── figures/                 # report figures (PDF + PNG), generated by scripts/*.py from results/ (DECISIONS #29)
├── corpus/                      # manifest.csv, selection.json, queries.txt, expected/ committed; mirror/, cache/ ignored
├── scripts/
├── dist/<ref>/                  # lab bundle built by scripts/bundle.sh (source + images + fetch.sh); ignored (DECISIONS #21)
├── dist/{control,outbox,incoming}/  # results on their way off the lab (scripts/collect.sh); ignored (DECISIONS #24)
├── test/load/results/
├── web/                         # static demo search page over the gateway's public API; not graded (DECISIONS #31)
└── results/<run_id>/            # raw benchmark/chaos output, one folder per run, never overwritten
```

---

## 5. Working Mode and Interaction Flow

### 5.1 No large code dumps
Never produce a large, multi-file change in one shot. Propose the next small step, implement it,
verify it (`go build`, `go test`, a manual check), then move to the next one.

### 5.2 Propose before coding
Before writing code for a non-trivial step, state in the chat what you are about to build and why,
in 2–5 sentences. Wait for acknowledgement on anything that affects more than one service or
touches a decision recorded in `DECISIONS.md`.

### 5.3 Ask before assuming
Any design ambiguity, any choice with more than one reasonable answer, or anything that would
commit the whole team (not just the person chatting) — ask, don't guess. Record the answer in
`DECISIONS.md` once given.

### 5.4 Explain fully in chat
Theory, trade-offs and the reasoning behind a technical decision belong in the conversation (and,
condensed, in `DECISIONS.md`) — not buried only in code comments, which §2.2 forbids anyway.

### 5.5 Phased roadmap
Follow the phases in `PLAN.md` (currently Phase 0 → 6: prepare/decide, common base, Design A,
Design B, experiments, report & video, defense prep). Do not start a later phase's code before the
current phase's "done when" condition in `PLAN.md` is met, unless `PLAN.md` itself says the two can
run in parallel.

**Phase-end review (mandatory, before marking any phase done).** Meeting a phase's "done when" is
not enough: before closing it, check what the phase produced against the goal of §1, the maximum
grade under the statement. Every phase in `PLAN.md` ends with an item for this review, and that
item is the last one ticked:
1. Re-read the sections of `docs/assignment/stage_3_instructions.md` the phase touches and the
   matching §3.2 items. For each, name the evidence that now exists (file, test, script, run ID,
   video timestamp) or mark it missing or partial. The statement's wording is the bar: for
   example, "distinct physical computers" and "readiness reflects the required index state".
2. Check what the grading blocks (§1) reward beyond working code:
   - evidence that can be traced to a run;
   - deployment that someone else can reproduce on the lab hardware from `README.md` and
     `RUNBOOK.md`;
   - documentation that matches the code;
   - nothing that will be hard to demonstrate in the video or to defend orally.
3. Turn every gap into a task in `PLAN.md`: in this phase if it blocks the phase, otherwise in
   the phase that owns it. Never accept a gap silently.
4. Write the result in the review item: the date, the statement sections checked, and the gaps
   found with where each one went. Present it to the Integrador in chat before marking the phase
   done.

This review is the Integrador's own check. Auditoría's phase-end review of
`docs/requirements_matrix.md` (§7) is independent and does not replace it.

### 5.6 `PLAN.md` — single source of truth for project state
`PLAN.md`, at the repository root, is the only place that says what is done, what is next, and what
is still open. Rules:
- **Read it at the start of every session**, beginning at its "Tarea inmediata" line — do not start
  working from memory of a previous session.
- **Update it when closing every subtask, inside that subtask's own commit**: mark the finished
  item done, set the next pending item as the new "Tarea inmediata", update the date, and write in
  "Último commit" the **subject line** of the commit you are about to make (a commit cannot contain
  its own hash, so the subject is the check). Then state the exact `git add` / `git commit` /
  `git push` commands used. A commit that changes the project without updating `PLAN.md` leaves the
  next account blind — `PLAN.md`'s handoff protocol detects it precisely because the latest commit
  must always include `PLAN.md`.
- **No exceptions, because of the account-handoff reality (§7).** The whole team runs Claude Pro,
  not Max; the Integrador account will run out of usage mid-task and another account will take
  over, with no memory of this conversation — only `PLAN.md` + `DECISIONS.md` + `git log` to go on.
  An unclosed subtask or a stale "Tarea inmediata" is not a minor omission here, it is the thing
  that makes a handoff silently redo work or silently skip it. Follow `PLAN.md`'s own "Protocolo de
  relevo entre cuentas" section literally, every time a session starts or ends.
- **Length:** unlike a team-dashboard `PLAN.md` meant for a 30-second skim, this one is primarily
  the agent's own continuity device across many sessions, so there is no hard 100-line cap — but
  still compress any closed phase to 1–2 lines once it is done, and keep anything long-form (design
  rationale, experiment results, math) out of it (see below). If it grows past roughly 300 lines,
  split the oldest closed-phase detail into an appendix or into `DECISIONS.md` rather than letting
  it become unreadable.
- **Content is strictly limited to:** current state, diagnosis, open tasks, and high-level
  decisions (a one-line pointer, not the rationale). **Forbidden in `PLAN.md`:** mathematical or
  algorithmic explanations, code snippets, and experiment results/figures — those belong in the
  chat explanation (§5.4), `DECISIONS.md`, and `docs/report`/`results/` respectively.
- **Language:** Spanish (§2.1 — this is an internal document, not an external deliverable).

---

## 6. Version Control Policy

- **Conventional Commits**, English, lowercase subject line, imperative mood: `feat: add consul
  readiness registration`, `fix: release lease on worker shutdown`. One logical change per commit.
- Change the relevant OpenAPI spec in the same commit that changes an endpoint (Stage 2 rule,
  unchanged).
- At the end of every subtask, state the exact commands used, e.g.:
  ```bash
  git add internal/discovery internal/tasks
  git commit -m "feat: add lease-based task queue for ingestion claims"
  ```
- **One branch per subtask, merged into `main` through a pull request** (`DECISIONS.md` #15):
  - Start from an up-to-date `main` (`git switch main && git pull`) and create
    `<type>/<short-topic>`, the type being the Conventional Commits one (`feat/shared-task-queue`,
    `docs/branch-workflow`).
  - Commit and push on that branch only. The subtask's closing commit includes `PLAN.md`, as §5.6
    requires, and is the last commit of the branch.
  - Open a PR into `main` whose description summarises the subtask and how it was verified. Per
    §7, **only the Integrador account merges to `main`**, once the subtask is verified.
  - Merge with **"Rebase and merge"** (or `git merge --ff-only` locally), **never squash**: the
    branch's commits must reach `main` with their subjects unchanged, so the last commit of `main`
    is still the subtask's closing commit and `PLAN.md`'s "Último commit" check keeps working.
    Delete the branch after the merge.
  - Never commit Integrador work directly to `main`. Exceptions, already in history: the Phase 0
    bootstrap commits and every subtask up to `f4e2d57` (2026-11-14) went straight to `main`.
- **No `develop` branch.** Before every lab deployment, the Integrador tags the `main` commit being
  deployed with an annotated `lab-YYYY-MM-DD` tag (`-2`, `-3`… for a second deployment that day)
  and pushes it; a pushed tag is never moved or deleted, and every `results/<run_id>/` records the
  tag and commit hash it ran (`DECISIONS.md` #17).
- **Push the branch as you go and at the end of every subtask.** The Integrador role passes between
  two people on two different computers; work that is committed but not pushed does not exist for
  the next account. A `wip:` commit goes to the subtask's branch, never to `main`.
- Non-Integrador commits may touch **only** these paths, never service code, deploy config or
  scripts: `results/<run_id>/` (new folders only) and `docs/cluster/inventory.md` (Laboratorio);
  `docs/requirements_matrix.md` (Auditoría); the "Inbox" section of `PLAN.md` (both). Always
  `git pull` before editing `PLAN.md`, and touch nothing in it outside the Inbox. These additive
  commits may go straight to `main`; the Integrador rebases the open subtask branch onto `main`
  before merging it.

---

## 7. Team Roles and Coordination

Full rationale in `CONTEXT.md`; the operational rules an agent must actually follow:

- **One Integrador account is the only writer of service code, deploy configuration, benchmark/
  chaos scripts and the report draft**, and is the only one who should ever be running this
  `CLAUDE.md` in a session that edits files under `cmd/`, `internal/`, `deploy/`, `scripts/`,
  `test/`, `docs/report/`.
- **Laboratorio** (2 people, no agent required) keeps `docs/cluster/inventory.md`, runs
  `RUNBOOK.md` commands on the physical cluster, triggers chaos scenarios, and commits new folders
  under `results/<run_id>/`. If something fails, they record it in `PLAN.md`'s Inbox with the exact
  error — they do not patch code.
- **Auditoría** (2 people, read-only agent use is fine) creates and keeps
  `docs/requirements_matrix.md` against this file's §3.2 checklist, in the style of Stage 2's
  compliance audit, and writes findings to the Inbox, never to code.
- **Handoff:** the Integrador role alternates between two named people (see `CONTEXT.md` §4), each
  on their own computer and Claude Pro account, never at the same time. The incoming one follows
  `PLAN.md`'s "Protocolo de relevo entre cuentas" before writing anything. There is exactly one
  Integrador at any moment.
- **Decisions inherited from Stage 2** (benchmark discipline, index layout, publication protocol,
  leases…) are listed at the end of `DECISIONS.md`. They stay in force unless a new entry there
  explicitly replaces one.
- Any decision that affects more than the Integrador's own next step gets written to
  `DECISIONS.md` **before** it is implemented, so the rest of the team can see and challenge it.

---

## 8. Pointers

| Need | File |
|---|---|
| Why this org structure, who does what | `CONTEXT.md` |
| What's done, what's next, open questions, Inbox | `PLAN.md` |
| Design decisions log, with alternatives and rationale | `DECISIONS.md` |
| Exact deploy/benchmark/chaos commands | `RUNBOOK.md` |
| Real cluster machines | `docs/cluster/inventory.md` |
| Requirement → evidence tracking | `docs/requirements_matrix.md` |
| The graded assignment statement | `docs/assignment/stage_3_instructions.md` (+ original PDF) |
| Decisions inherited from Stage 2 | `DECISIONS.md`, final section |
| Stage 2's own Stage-3 migration notes | `../stage_2/docs/replicas_and_threads.md`, `../stage_2/docs/architecture.md` |
