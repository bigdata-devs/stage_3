# Demonstration video: script

**Final video:** [https://youtu.be/PJhArROMlWI](https://youtu.be/PJhArROMlWI), unlisted, 5 min 34 s, uploaded on
2026-12-13. The time each scene starts is in the report's table "Video scenes" (section 4.9).

Draft by the Integrador (2026-12-08) for task P4 in `PLAN.md`. **Alejandro and Carlos own the video:**
they review this script, change what they want, record it during the Thursday session and edit it.

Revised by Alejandro and Carlos (2026-12-10), on top of the recording decisions of 2026-12-09: the
fault scenes now show the batch submitted one second before the kill (the takeover is then
guaranteed to be visible) and both reconciliations of a fault block (`stale`/`in_progress` while
the node is down, `lost=0` after the window), and the phone at the sixth computer films until the
final integrity line (about second 480), not until just after the restoration.

## What the statement asks (§7.1)

- Recorded in the lab, on the assigned hardware.
- 4–7 minutes, never more than 10.
- Unlisted on YouTube, titled `[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`, and linked
  from the report and `README.md`.
- It shows:
  - both deployments, with the service instances on different hosts;
  - a representative workload;
  - evidence of discovery and healthy routing;
  - a controlled node failure and how the surviving instances behave;
  - the recovery or the data checks.
- Narration or captions name the run and the evidence shown.

The full measurements go in the report and the repository, not in the video.

## How it is made

- **Nothing extra runs for the video.** It records the screens while the Thursday runs of
  `RUNBOOK.md` ("Fifth lab session") happen, and the edit keeps the best minutes.
- **Captions, in English, added when editing.** Nobody talks to the camera in the lab. A voice-over
  can be recorded later over the edited video, also in English.
- **Two screens and the phones:**
  - the **sixth computer** (the load generator): `block.sh` and the control outputs. Alejandro sits
    there and **films it with his phone**, never with the screen recorder (see below);
  - **`pc-1427`** (infra): `node.sh status` and the gateway counter. Carlos sits there and records it
    with Fedora's screen recorder;
  - a **phone** for the room and the machines; in scene 5, the person at `pc-1424` films its screen
    with their own phone once `fault.sh` is launched, since it waits for its second by itself.
- **No screen recorder on the sixth computer (decided by Tomás, 2026-12-09).** The recorder
  encodes video on the CPU, and the sixth computer is the bottleneck of the measurements: it used
  10.7–11.7 of its 12 threads from 100 clients up in `lab-2026-12-09-a-levels`. Recording it would
  lower the searches/s of a recorded block (`a-c4`) against its unrecorded pair (`b-c4`).
- **Screen recorder on `pc-1427` only:** Fedora's recorder (Print Screen, then the video switch;
  stop it from the top bar). `pc-1427` has CPU to spare (about 2.5 of 12 threads in use), but the
  recorder still shows in its measured CPU, so the README of every recorded run says it was
  recording. The files go to `~/Videos/Screencasts`. Tested in Wednesday's rehearsal on a free lab
  computer: it works.
- **Copy every recording to the USB stick before 18:15 on Thursday.** At 18:30 a class uses the
  room and its computers are restarted: what is left on their disks is lost.
- **Readable terminals:** before recording, enlarge the terminal font (Ctrl+Shift++) and clear the
  screen.
- **Paper labels:** a sheet with the machine name (`pc-1427`, `pc-1424`…, and the sixth computer's)
  on each monitor, so the phone shot shows which computer is which.

## The gateway counter

Scenes 4, 5 and 7 show which instances answer searches, second by second. On `pc-1427`:

```bash
scripts/watch_gateway.sh pc-1427
```

It prints one line per second with the requests each search instance served and the ones that did
not answer `200`, and a `>>>` line whenever the gateway's routing pool changes:

```
11:35:20  pc-1415=212  pc-1416=208  pc-1423=215  pc-1424=209  errors=0
>>> 2026-12-07T11:35:21Z [GATEWAY] routing membership search_replicas=[...]
11:35:21  pc-1415=281  pc-1416=279  pc-1423=284  errors=0
```

It only reads the gateway's log, so it adds no request to the measured blocks. Stop it with Ctrl+C.

## Scenes

About 6 minutes in the final cut. "When" refers to the steps of `RUNBOOK.md`, "Fifth lab session".

| # | Scene | When it is recorded | Final length |
|---|---|---|---|
| 0 | Title | Made when editing | 10 s |
| 1 | The lab and its machines | Set up, before Design A starts | 30 s |
| 2 | Design A deployed | Design A, step 2 | 45 s |
| 3 | Correct results | Design A, step 3 (`a-load`) | 20 s |
| 4 | Workload and healthy routing | Design A, step 4 (`a-c4`) | 45 s |
| 5 | A node fails in Design A | Design A, step 7 (`a-f1`) | 90 s |
| 6 | Design B deployed | Design B, steps 2–3 (`b-load`) | 45 s |
| 7 | A node fails in Design B | Design B, step 5 (`b-f1`) | 60 s |
| 8 | Where the evidence is | Made when editing | 20 s |

### 0. Title

A still frame with the title of the video and the group's five names.

> Caption: *Boogle Engine, Stage 3: a search engine on a cluster of six lab computers, deployed with
> two designs and tested with node failures.*

### 1. The lab and its machines

- **Phone:** a slow pan over the six computers with their paper labels.
- **`pc-1427` screen:** `cat deploy/cluster/lab.hosts`, the cluster file: one line per machine with
  its IP, its kind and its roles.

> Caption: *Six lab computers on one wired network. `pc-1427` runs the infrastructure (gateway,
> Consul server, Garage, a MongoDB member). Four workers each run ingestion, indexing and search.
> The sixth computer generates the load and serves the books.*

### 2. Design A deployed

- **`pc-1427` screen:** `scripts/node.sh status $M $F`. Scroll slowly through:
  - the Consul members: six machines `alive`, each with its own IP;
  - the MongoDB replica set: one `PRIMARY` and two `SECONDARY` on three different computers;
  - the routing pool: four `server` lines, one search instance per worker.
- **A worker's screen**, any of the four: `docker logs boogle-$M-worker-1 2>&1 | grep "index snapshot loaded"`.

> Caption: *Design A: every search instance holds a full copy of the index in memory. Indexers
> publish versioned snapshots to Garage; each instance downloads one and only then joins the
> gateway's pool. Run `lab-2026-12-10-a-load`.*

### 3. Correct results

- **Sixth computer screen:** the end of the query check, `checked=29 mismatched=0`.

> Caption: *Before measuring speed, 29 fixed queries are checked against answers computed from the
> books, not from the cluster: 29 of 29 correct.*

### 4. Workload and healthy routing

- **Sixth computer screen:** `block.sh scaling lab-2026-12-10-a-c4 …` running, with k6's progress.
- **`pc-1427` screen:** the gateway counter, during the 200-client level (any minute after the
  warm-up). Four columns of similar size, `errors=0`.

> Caption: *k6 on the sixth computer sends searches at a growing number of clients. The gateway
> spreads them over the four ready search instances, discovered through Consul. Run
> `lab-2026-12-10-a-c4`.*

### 5. A node fails in Design A

The longest scene: it shows the fault, the surviving instances, the takeover and the recovery.
Start recording both screens (the phone at the sixth computer, the recorder on `pc-1427`) **before
second 0** printed by `block.sh`; the phone at `pc-1424` starts once `fault.sh` is launched. The
recorder on `pc-1427` can stop about 30 s after the restoration (second 180), but **the phone at
the sixth computer keeps filming until `block.sh` prints the `control reconcile-after` line, about
second 480**: the final integrity line only arrives when the measurement window closes, five
minutes after the restoration. The edit speeds up the waits (×4–×8, with a caption saying so).

- **Sixth computer screen:** `block.sh fault lab-2026-12-10-a-f1 …` printing second 0 and the
  command for `pc-1424`. The block submits the batch of 20 new books at **second 59, one second
  before the kill** (`BATCH_LEAD_S=1`), on purpose: `pc-1424` dies holding tasks of the batch, so
  the takeover is guaranteed to be visible.
- **Phone, at `pc-1424`:** the person running `fault.sh kill`, and its output at second 60.
- **`pc-1427` screen, the gateway counter:**
  - the `pc-1424` column disappears about 5 s after the kill;
  - a `>>>` line: the routing pool without `pc-1424`;
  - the other three columns grow, still `errors=0`;
  - after the restoration, a `>>>` line with `pc-1424` again, and its column back.
- **A surviving worker's screen**, about 30 s after the kill (leases are 30 s long):
  `docker logs boogle-$M-worker-1 2>&1 | grep "attempt=2"`. The tasks `pc-1424` held, claimed again
  by another worker once their lease ran out.
- **Sixth computer screen, second 150, while `pc-1424` is still down:** the line `block.sh` prints
  for `control reconcile-during`. In the recorded run it reads `lost=0 … stale=0 in_progress=0
  intact=1180 retried_tasks=4`: by second 150 the four tasks `pc-1424` held had been taken over
  (second 89) and the batch was already visible on the three surviving workers (second 146), so
  every book is intact while a machine is still down. A book still being worked on would show as
  `in_progress`, and one indexed but not yet in the served snapshot as `stale`: delayed, **not
  lost**. This is the distinction §5.3 of the statement asks for.
- **Sixth computer screen, about second 480, when the window closes:** the `control reconcile-after`
  line: `lost=0 corrupt=0 duplicated=0 … stale=0 in_progress=0 intact=1180 retried_tasks=4`.
  `retried_tasks` counts every task with more than one attempt in the whole database, not only in
  this block; in `a-f1` the four are all from this fault. (The run's repository summary,
  `results/<run_id>/summary.md`, section "Integrity (§5.3)", puts the two reconciliations side by
  side and lists those tasks.)

> Captions, in order:
> - *Second 59: a batch of 20 new books is submitted, one second before the fault, so the failing
>   machine holds real tasks. Second 60: every container of `pc-1424` is killed while searches are
>   running. Run `lab-2026-12-10-a-f1`.*
> - *About 5 s later the gateway drops `pc-1424`; the other three instances keep answering, with no
>   errors.*
> - *The tasks `pc-1424` held are taken over by another worker when their lease expires
>   (`attempt=2`).*
> - *Second 150, reconciliation while the node is down: `lost=0`, all 1,180 books intact. The 4
>   tasks of `pc-1424` were already taken over, and the new batch is visible on the three
>   surviving workers.*
> - *Second 180: `pc-1424` is restored, loads the current snapshot and joins the pool again.*
> - *End of the window, second reconciliation: `lost=0`, 1,180 books intact, and
>   `retried_tasks=4`: the four tasks taken over. Nothing was lost.*

### 6. Design B deployed

- **`pc-1427` screen:** `scripts/node.sh status pc-1427 $F` with `F=deploy/cluster/lab-b.hosts`.
  Scroll through:
  - the two shards and the config servers, each a replica set on three computers;
  - "Index placement": `chunk MinKey -> lentement on boogle` and `chunk lentement -> MaxKey on
    boogle-rs1`, and the postings on each shard;
  - the routing pool, four search instances.
- **Sixth computer screen:** `checked=29 mismatched=0` again.

> Caption: *Design B: no search instance holds the index. It is split by term into two shards, each
> replicated on three computers; every search reads it through MongoDB's router. Same 29 of 29.
> Run `lab-2026-12-10-b-load`.*

### 7. A node fails in Design B

The same recording as scene 5, shorter in the edit: the batch submitted one second before the kill,
the gateway counter losing `pc-1424` with `errors=0`, `attempt=2` in a surviving worker, and the
two `reconcile finished` lines on the sixth computer. Design B has no snapshots, so no book is ever
`stale`, and every published book stays visible through the surviving members of the shard. In
the recorded run both lines read `lost=0 … intact=1110 retried_tasks=3`. Only 1 of those 3 tasks
is from this fault (book 24967, taken over by `pc-1423` at second 89); the other 2 are from the
base load of `b-load`, because `retried_tasks` counts the whole database
(`results/lab-2026-12-10-b-f1/README.md`).

> Captions:
> - *The same fault in Design B: `pc-1424` also holds a copy of the lower shard, which keeps two of
>   its three members and goes on serving. Run `lab-2026-12-10-b-f1`.*
> - *Reconciliation while the node is down and after the window: `lost=0`, all 1,110 books intact.
>   The one task `pc-1424` held was taken over by `pc-1423` (`attempt=2`).*

### Epilogue (added in the edit): the web front-end

About 15 seconds of the static search page of `web/`, recorded on a laptop running the
single-computer stack, between scene 7 and scene 8. It is not a lab run and the statement does not
grade it; its caption says so. It shows three searches: `sherlock holmes`, `captain ahab` and
`zzzzqx`, which has no results.

### 8. Where the evidence is

A still frame:
- `https://github.com/bigdata-devs/stage_3`;
- every run shown is in `results/<run id>/`, with its logs, measurements and `summary.md`;
- the comparison and the recommendation are in the report.

## After the session

1. Copy every recording, from `pc-1427` and from the phones, to the USB stick before leaving the
   lab (before 18:15 on Thursday).
2. Edit with any editor (Clipchamp comes with Windows): cut, speed up the waits, add the captions,
   check that the length is 4–7 minutes.
3. Upload it to YouTube as **unlisted**, with the exact title above.
4. Fill in the table below with the start time of each scene in the final video. The report cites
   these timestamps (§6.1, "Results"). Give the link and the table to the Integrador.

| # | Scene | Starts at | Run |
|---|---|---|---|
| 1 | The lab and its machines | | — |
| 2 | Design A deployed | | `lab-2026-12-10-a-load` |
| 3 | Correct results | | `lab-2026-12-10-a-load` |
| 4 | Workload and healthy routing | | `lab-2026-12-10-a-c4` |
| 5 | A node fails in Design A | | `lab-2026-12-10-a-f1` |
| 6 | Design B deployed | | `lab-2026-12-10-b-load` |
| 7 | A node fails in Design B | | `lab-2026-12-10-b-f1` |

**If a run is repeated** (for example `a-f1-2`), the captions and the table name the run that was
actually recorded.
