# Requirements Matrix — Stage 3

Requirement → evidence tracking for the graded assignment. **Owner:** Auditoría (Aythami), per
`CONTEXT.md` §4. **Source of truth:** `CLAUDE.md` §3.2, which mirrors the statement
([`docs/assignment/stage_3_instructions.md`](../docs/assignment/stage_3_instructions.md)); if this
file and the statement ever disagree, the statement wins and this file is fixed.

**How to use it**

- One row per requirement of `CLAUDE.md` §3.2. `Evidence` names a file, script, run ID or test that
  proves the requirement today; `Gap / next check` says what is still missing and where it will be
  produced (lab session or task ID from `PLAN.md`).
- A row is ✅ only when the evidence exists **in this repository** — an intention, a plan or a
  rehearsal on a laptop does not count where the statement demands the lab.
- Gaps found here are written to the **Inbox** of `PLAN.md` (author, date, requirement, exact
  missing item) so the Integrador can process them; this file is never used to modify code.
- **Update protocol:** refresh after every lab session (S1/S2 `lab-2026-12-07`, rehearsal
  `lab-2026-12-09`, experiments S3 `lab-2026-12-10`) and do a final pass on Friday 2026-12-11
  before the report is written (`PLAN.md` A2 requires this matrix green).

**Legend:** ✅ evidence exists · 🔶 partial (some evidence, a run or document still missing) ·
❌ not yet produced.

---

## A. Architecture, coordination and routing (statement §2, §3)

| ID | Requirement | Statement | Status | Evidence | Gap / next check |
|---|---|---|---|---|---|
| A1 | ≥2 running instances of Crawling, Indexing and Search per design, each pair on **distinct physical computers**; hosts, worker identities, process replicas and thread counts reported separately | §2.1 | 🔶 | Topology of 4 workers × 3 roles on 4 distinct hosts in [`docs/design_a.md`](design_a.md) and [`docs/design_b.md`](design_b.md) ("Topology in the lab"); real hosts in [`docs/cluster/inventory.md`](cluster/inventory.md); thread counts recorded per run as the `[WORKER] concurrency` log line and reported by `cmd/runreport` ("Threads per worker (§2.1)", `DECISIONS.md` #28) | Lab runs of both designs: `lab-2026-12-07-design-a` / `-design-b` (PLAN L1/L2). The 2026-11-18 phase-1 run proves 5 machines but only the common base, not a compared design |
| A2 | Service replica ≠ data replica: both counted and reported separately | §2.1 | ✅ | [`docs/design_a.md`](design_a.md) "Where documents and the index live" (index served = 1 copy per instance; datamart = 3) and [`docs/design_b.md`](design_b.md) (index = 2 shards × 3 copies, searches hold none); `docs/coordination.md` "Support infrastructure and application workers" | Repeats in the report (A2 of `PLAN.md`) |
| A3a | **Crawling:** how crawlers claim work, avoid duplicate downloads, and make completed documents reachable by indexers on other nodes | §2.1 | ✅ | Atomic claim of the shared task list, cluster-wide single-flight and completion marker written last: [`docs/coordination.md`](coordination.md) "The life of a book" + `DECISIONS.md` #16, #14; code `internal/tasks`, `internal/objectstore`; tests `internal/tasks/runner_test.go`, `internal/objectstore/*_test.go` | Lab confirmation per design arrives with A1 (same runs) |
| A3b | **Indexing:** which updates each indexer owns, how retries are handled, when an update is ready for search | §2.1 | ✅ | [`docs/coordination.md`](coordination.md) (claim/lease/fencing, backoff, `index:<id>` chained only after the marker); visibility rule per design in `docs/design_a.md` "When a search can see an update" and `docs/design_b.md` idem; `DECISIONS.md` #16, #25, #3 | Same runs as A1 |
| A3c | **Search:** gateway selects only ready backends; searches return expected results even when data lives on another node | §2.1 | 🔶 | Readiness-based routing [`docs/discovery.md`](discovery.md); expected answers checked with `control -check-queries` against [`corpus/expected/`](../corpus/expected/) (`DECISIONS.md` #23): 29/29 in `results/lab-2026-12-02-*` and in both laptop rehearsals | 29/29 with each **design** in the lab: `lab-2026-12-07-design-a` / `-design-b` |
| A4 | Interchangeable workers: role change by configuration without source changes | §2.2 | ✅ | One binary `cmd/worker` with `-roles` (`DECISIONS.md` #13), `cmd/worker/roles.go`; deploy config `deploy/cluster/*.hosts` (one line per machine) | — |
| A5 | Node-by-task matrix with evidence of ingestion, indexing and search **for each worker**, each entry linked to task/request ID and node; supporting infrastructure identified separately | §2.2 | 🔶 | Generator `scripts/node_task_matrix.sh`; matrix of the common base in `results/lab-2026-12-02-base/README.md` (4 workers, the 3 trades, IDs); infrastructure separated in `docs/design_a.md` / `docs/design_b.md` topology tables | Matrices of designs A and B in the lab: `lab-2026-12-07-design-a` / `-design-b` (PLAN L1/L2) |
| A6 | Coordination and state **per design**: document placement and durability, index placement and replication, visibility rule, and the components the cluster still depends on with every application service replicated | §2.3 | ✅ | `docs/design_a.md` sections "Where documents and the index live", "How the index is published and replicated", "When a search can see an update", "What the cluster still depends on"; `docs/design_b.md` sections "Where documents and the index live" (placement and durability), "How the index is split" (split and replication), "How the index is written" and "When a search can see an update" (visibility), "What the cluster still depends on"; `docs/coordination.md` "What the designs still add" | — |
| A7a | Newly assigned worker reaches document and index state **without manual file copying** | §2.3 | ✅ | Books from the shared bucket `internal/objectstore` (marker `complete/<id>`); Design A instance rebuilds from the published snapshot (`internal/memindex`, `docs/design_a.md`); Design B needs no local index (`docs/design_b.md`) | Observed in the lab with the empty-node scenario: pending in S1/S2 (type of failure recorded per `DECISIONS.md` #9) |
| A7b | Work is found, claimed, reported and **resumed after failure**; indexer receives a document only once it is ready | §2.3 | 🔶 | [`docs/coordination.md`](coordination.md) "What happens when a piece fails"; lease + fencing token and takeover mechanism proven by the test `TestExpiredLeaseLetsAnotherWorkerTakeOverAndFencesTheOldOne` (`internal/mongodb/task_queue_test.go`: expired lease ⇒ second worker claims with `token+1`/`attempts=2`, the old one fenced with `ErrLeaseLost`); laptop fault rehearsal `fault-b` recorded 27 tasks reclaimed with `attempts: 2` (`DECISIONS.md` #28). Not counted as lab proof: `results/lab-2026-12-02-base/` shows no takeover (`retried_tasks=0` in E4c, fixed by PR #60) and a single host does not count (§2.1) | Takeover observed **in the lab** during the official fault runs: F1–F3 (S3) |
| A8a | Automatic discovery of new/replaced instances and readiness-based routing; readiness reflects the **required index state**, not just "process up" | §3.3 | ✅ | [`docs/discovery.md`](discovery.md) ("What ready means per role"), Consul + consul-template + nginx `DECISIONS.md` #18; Design A readiness = loaded snapshot within T (`docs/design_a.md`); Design B readiness = both shards readable (`docs/design_b.md`) | — |
| A8b | Public API route, internal endpoint and gateway path translation documented; internal/health endpoints outside the public API | §3.3 | ✅ | [`docs/discovery.md`](discovery.md) "Public API, internal endpoints and path translation"; gateway publishes only `/search*`, `/books/*`, `/swagger/search/*` (`deploy/gateway`) | — |
| A8c | **Trace per design:** one instance joining, one leaving the routing pool, one recovered serving again, with health states, effective routing membership, backend request IDs and propagation time | §3.3 | 🔶 | Tool `scripts/trace_discovery.sh` (`DECISIONS.md` #18); rehearsed for A (`DECISIONS.md` #25 step 5) and B (`#3` step 3) on a laptop; contract in `docs/discovery.md` "Tracing a join, a leave and a recovery" | Lab traces `lab-2026-12-07-discovery-a` / `-discovery-b` (PLAN L1/L2); laptop timings do not count |

## B. Comparative benchmark (statement §4)

| ID | Requirement | Statement | Status | Evidence | Gap / next check |
|---|---|---|---|---|---|
| B1 | Workload and the question the comparison answers written down **before measuring** | §4.1 | ✅ | `DECISIONS.md` #28 §1–2 (business question, hypothesis H14, four phases, query mix with shard labels) | — |
| B2 | Paired runs: same corpus, tokenizer, query set, expected results, budgets and load settings; unavoidable differences listed; **query equivalence checked before comparing speed** | §4.1 | 🔶 | Same corpus [`corpus/manifest.csv`](../corpus/manifest.csv), tokenizer `internal/indexer` (H2), query set `corpus/queries.txt`, oracle + `control -check-queries` (`DECISIONS.md` #23), workload `corpus/workload.json`; unavoidable differences listed per design in `DECISIONS.md` #3 §10 and #28 | Equivalence run per design before the S3 speed runs (RUNBOOK "Fifth lab session", phase 2) |
| B3 | Matched baseline + ≥3 comparable scaling configurations; physical computers vs service instances reported separately; hardware, network, runtimes, data placement recorded; warm-up, window, concurrency, repetitions; raw results with run IDs | §4.1 | 🔶 | Design: base + C2/C3/C4 on distinct machines (`DECISIONS.md` #28 §3–5); warm-up 20 s, 30 s window, 1/25/100/200 clients (provisional: fixed by the short run of L4 — "if 200 does not saturate, raise it", `DECISIONS.md` #28.5, `PLAN.md` L4), 3 repetitions, `block.sh` implements it (`scripts/block.sh`); hardware per run in `docs/cluster/inventory.md` + `sampler` meta | Client levels fixed at L4 (Wed 9); executions themselves: `lab-2026-12-10-<a|b>-<load|c4|c3|c2|base>` (PLAN L6) |
| B4 | Measurements: ingestion docs/s with completion point; indexing postings/s; search QPS, mean/p95/max latency, errors, timeouts; **index freshness**; resources per node incl. replicas and supporting processes; recovery (outage/recovery time, task takeover, integrity) | §4.2 | 🔶 | All six tools built and tested (`DECISIONS.md` #28 E2): `control` (ingest/index rates), k6 (search), `control -batch` freshness probe, `deploy/sampler/sample.sh` (CPU/RAM/net per machine and container), `fault.sh` + `runreport` (recovery); units and start/stop defined in #28 §4 | Numeric results with run IDs: S3 (PLAN L6) |
| B5 | Results side by side with run IDs and units; **recommendation** for the tested workload with trade-offs, limits, what would change the decision; inconclusive results reported as such | §4.3 | ❌ | — | PLAN **A1** (Tomás), after L6; report section A2 |

## C. Fault tolerance (statement §5)

| ID | Requirement | Statement | Status | Evidence | Gap / next check |
|---|---|---|---|---|---|
| C1 | Before each fault: healthy baseline, expected behavior, **declared supported failure limit** and restoration procedure; the induced failure type recorded | §5 | ✅ | Declared limits in [`docs/design_a.md`](design_a.md) (up to 3 machines) and [`docs/design_b.md`](design_b.md) (up to 2); baseline/expected/restoration per fault in `RUNBOOK.md` "Fifth lab session"; `scripts/fault.sh` records process-stop vs other types (`DECISIONS.md` #28 PR 4a, #9) | — |
| C2 | Scenarios in **each design**: 1 node (mandatory) while queries + ingestion/indexing are active; 2–3 nodes lost **concurrently** and kept down during the window; comparable baseline restored between runs; beyond-limit runs labelled *limit tests* | §5.1 | 🔶 | F1/F2/F3 defined identically for A and B with their limit labels (`DECISIONS.md` #28 §6); batch submitted 1 s before the kill so tasks are in flight (`DECISIONS.md` #28 "la tanda justo antes de la caída"); rehearsed on a laptop only (single host ⇒ does not count, §2.1) | Runs `lab-2026-12-10-<a|b>-<f1|f2|f3>` (PLAN L6); F3 is a *limit test* for B; optional Design B limit run `lab-2026-12-10-b-f4` (`RUNBOOK.md` "Fifth lab session", only if time is left: `pc-1424` + `pc-1423` down, config servers without majority) |
| C3 | **Availability:** requests before/during/after the fault; successes, failures, timeouts, retries, stale or incomplete responses, latency, any no-service period; correlated with readiness changes, traffic redistribution and task takeover; when the recovered node receives work again; outage duration reported | §5.2 | 🔶 | k6 raw per-second data + gateway retry/stale-answer counters + readiness timeline in `cmd/runreport` (`timeline.csv`, `summary.md` four windows; `DECISIONS.md` #28 PR 5b and "reintentos y respuestas obsoletas") | Same S3 runs; report must state any period with no service explicitly |
| C4 | **Integrity:** document IDs, checksums, index versions reconciled before/during/after the fault; missing, duplicated or stale work identified; temporary inaccessibility vs permanent loss; unacknowledged tasks retried/resumed; per design: node losses tested, runs with no interruption, runs with no loss — each linked to logs | §5.3 | 🔶 | `control -reconcile` with classes `lost/corrupt/unpublished/not_visible/inaccessible/duplicated/stale` (`DECISIONS.md` #28 PR 4b + "trabajo duplicado y obsoleto"); checksums from [`corpus/manifest.csv`](../corpus/manifest.csv) and `workload.json` probes; laptop checks: 1,040/1,040 intact after F1 in both designs | Official reconciliations in S3 runs; the "no interruption / no loss" claims per design go in the report (A1) |
| C5 | End-to-end traceability: every state-changing operation and chaos-relevant log line carries a task/request ID **and** the node | §2.1/§5 | ✅ | `internal/logctx` + rule in `CLAUDE.md` §3.2, built in Phase 1 (`DECISIONS.md` #19); task matrix generator consumes it (`scripts/node_task_matrix.sh`); gateway `X-Request-ID` / `X-Served-By` (`docs/discovery.md` "Request identifiers") | — |

## D. Deliverables (statement §6, §7)

| ID | Requirement | Statement | Status | Evidence | Gap / next check |
|---|---|---|---|---|---|
| D1a | Repository: service source; **separate deployment configuration per design**; scripts that reproduce workloads and fault tests; dataset or reproducible acquisition instructions; expected query results | §6.2 | ✅ | Source `cmd/`, `internal/`; `deploy/design-a/` and `deploy/design-b/` selected with `DESIGN=a|b`; `scripts/{block,fault,collect,bundle,fetch,node}.sh`; dataset [`corpus/README.md`](../corpus/README.md) + `manifest.csv`; [`corpus/expected/`](../corpus/expected/) | — |
| D1b | Repository: raw logs and measurements, and a **mapping from run IDs to reported figures** | §6.2 | 🔶 | Raw runs collected so far: `results/lab-2026-11-18-phase1/`, `results/lab-2026-12-02-{smoke,base}/`; collection pipeline `scripts/collect.sh` (`DECISIONS.md` #24) | S1/S2/S3 runs (L1–L6) and the run ID → figure table in the report (PLAN A1) |
| D1c | `README.md`: prerequisites and versions, how to deploy **each design** on the lab machines, tool configuration, video link | §6.2 | 🔶 | Prerequisites and repo layout in [`README.md`](../README.md); exact per-design lab procedures in `RUNBOOK.md` (sections "Third/Fourth/Fifth lab session") | README still marked *work in progress*: rewrite with per-design deploy + tool config + video link (PLAN A2) |
| D2 | Report PDF: cover page, objectives/alternatives, deployment and coordination (diagrams, hosts, matrix, placement, ownership, discovery), method, results with run IDs and video timestamps, design choice with evidence/limits | §6.1 | ❌ | Section list prepared in `CLAUDE.md` §3.2 and `PLAN.md` A2 | PLAN **A2** (Tomás, 11–12 Dec); review by Aythami required by its "Hecha si" |
| D3 | Video: 4–7 min (max 10), recorded in the lab on the assigned hardware, unlisted YouTube, title `[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`, showing both deployments on different hosts, workload, discovery and healthy routing, a controlled node failure, surviving instances and recovery/data checks, with run identified in narration/captions | §7.1 | ❌ | Script task PLAN **P4** (Alejandro y Carlos), gated by E1 and L6 | Recorded during S3 (L6); link goes to README and report |

---

## Mapping of the statement's five "Required Work" items

| Required Work (intro) | Rows |
|---|---|
| ≥2 instances of Crawling, Indexing, Search on different nodes per design | A1, A4 |
| Interchangeable workers with a node-by-task record | A4, A5 |
| Automatic discovery and readiness-based routing | A8a–c |
| Comparison under load with controlled node failures, availability and integrity checked separately | B1–B4, C1–C4 |
| A recommended design with evidence, limits and conditions that would change the decision | B5, D2 |
