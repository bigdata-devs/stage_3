# Runbook

Exact commands to deploy Boogle Engine on several machines. Every command runs from the root of
the repository, in Git Bash on the Windows laptops and in bash on the Linux lab machines. The
design behind them is `DECISIONS.md` #20; how the pieces coordinate and fail is in
[docs/coordination.md](docs/coordination.md).

The lab machines start empty and cannot clone the private repository. They get the code and the
images from the **lab bundle** ([The lab bundle](#the-lab-bundle), `DECISIONS.md` #21). The first
session follows [First lab session](#first-lab-session), the second
[Second lab session](#second-lab-session-2026-12-02), the third
[Third lab session](#third-lab-session-2026-12-07-design-a), the fourth
[Fourth lab session](#fourth-lab-session-2026-12-07-after-the-third-design-b), and the experiments
[Fifth lab session](#fifth-lab-session-2026-12-10-the-experiments).

## 1. The machines

| Kind | How many | Runs | Stopped in chaos tests? |
|---|---|---|---|
| `infra` | exactly 1 | Garage, the Consul server, the search gateway | no: the gateway and the Consul server are declared dependencies (`DECISIONS.md` #26) |
| `worker` | the rest (≥ 2, 4 in the lab) | a Consul client agent and one `cmd/worker` with the roles of its line | yes |
| `data` (a mark, not a kind) | exactly 3: the infra machine and two workers | one member of the MongoDB replica set (datamart and task list), on top of what its kind runs | yes, at most one of the two workers at a time within the declared limit (`DECISIONS.md` #26) |
| load generator | 1 laptop, not in the cluster file | the book mirror (`cmd/corpus serve`), the image bundle, k6 | no |

The **cluster file** (`deploy/cluster/*.hosts`) has one line per machine:

```
MIRROR_URL=http://192.168.1.50:8080
RESULTS_URL=http://192.168.1.50:8090/upload
# name    lan_ip          kind    roles                      options
infra     192.168.1.10    infra   -                          data
lab-2     192.168.1.11    worker  ingestion,indexing,search  data
lab-3     192.168.1.12    worker  ingestion,indexing,search  data
lab-4     192.168.1.13    worker  ingestion,indexing,search
```

- The `lan_ip` is the address the other machines reach this one at. It is written in the file, never
  guessed (`DECISIONS.md` #6): on Linux `ip -4 addr`, on Windows `ipconfig`.
- To change what a worker does, edit its `roles` and run `scripts/node.sh up` on it again: no code
  changes (assignment §2.2). The `lab.hosts` used in each lab session is committed with that
  session's `lab-YYYY-MM-DD` tag, as the record of which machine ran which roles.
- `MIRROR_URL` points the ingestion role at the book mirror on the load-generator laptop
  (`DECISIONS.md` #8). Without it, ingestion downloads from `gutenberg.pglaf.org`.
- `RESULTS_URL` is where each machine sends its results at the end of a run: the laptop's bundle
  server ([section 7](#7-take-the-results-off-the-lab), `DECISIONS.md` #24).
- `data` marks the three machines that hold a member of the MongoDB replica set. Every process
  gets a `MONGO_URI` listing the three, built by `scripts/node.sh`, and follows the primary when it
  changes. The infra machine is the preferred primary.

Start from `deploy/cluster/example.hosts`:

```bash
cp deploy/cluster/example.hosts deploy/cluster/lab.hosts
```

## 2. Ports and the Windows firewall

| Machine | Port | Used by |
|---|---|---|
| infra | 8300/tcp | Consul RPC, client agents to the server |
| infra and workers | 8301/tcp and 8301/udp | Consul gossip between all agents |
| data machines | 27017/tcp (`mongo=`) | MongoDB replica set: from every process and between the members |
| infra | 3900/tcp | Garage S3 API, from the workers |
| infra | 7003/tcp | the public Search API (gateway) |
| workers | 7000/tcp | the worker's HTTP API, from the gateway and the Consul checks |

The Consul HTTP API (8500) and the gateway's `/routing` (8081) stay on each machine's loopback.

On a **Windows laptop**, open the inbound ports once, in a PowerShell **run as administrator**. On
the infra laptop:

```powershell
New-NetFirewallRule -DisplayName "Boogle infra TCP" -Direction Inbound -Protocol TCP -LocalPort 8300,8301,27017,3900,7003 -Action Allow
New-NetFirewallRule -DisplayName "Boogle infra UDP" -Direction Inbound -Protocol UDP -LocalPort 8301 -Action Allow
```

On a worker laptop:

```powershell
New-NetFirewallRule -DisplayName "Boogle worker TCP" -Direction Inbound -Protocol TCP -LocalPort 7000,8301 -Action Allow
New-NetFirewallRule -DisplayName "Boogle worker UDP" -Direction Inbound -Protocol UDP -LocalPort 8301 -Action Allow
```

On a worker laptop marked `data`, also:

```powershell
New-NetFirewallRule -DisplayName "Boogle data TCP" -Direction Inbound -Protocol TCP -LocalPort 27017 -Action Allow
```

The network must also let laptops talk to each other: eduroam usually does not. Use the lab's
wired network or a router of our own.

## 3. Check the network before deploying

On every machine:

```bash
scripts/net_check.sh deploy/cluster/lab.hosts
```

Before anything runs, every port should say `refused`, which means the machine answered. `timeout`
means a wrong IP, a closed firewall or an isolating network: fix it before going on.

## 4. Bring the cluster up

The images must already be on every machine. On a laptop, build them from the repository
(`docker compose build`). In the lab, `fetch.sh` loads them from the lab bundle
([The lab bundle](#the-lab-bundle)), and every command below runs from `~/boogle`.

**Start from clean machines.** The lab disks keep everything between sessions, and Docker restarts
the previous session's containers at boot (`DECISIONS.md` #9). On every machine, before the first
command below, remove the Boogle containers, volumes and networks:

```bash
docker ps -aq --filter "name=boogle-" | xargs -r docker rm -f
docker volume ls -q | grep '^boogle-' | xargs -r docker volume rm
docker network ls -q --filter "name=boogle-" | xargs -r docker network rm
```

A cluster file with `DESIGN=a` or `DESIGN=b` deploys that design: `node.sh` loads
`deploy/design-<x>/design.env` ([deploy/design-a](deploy/design-a/README.md)).

First the MongoDB replica set (`DECISIONS.md` #26). On each of the three `data` machines, with its
own name, start only its member:

```bash
scripts/node.sh data lab-2 deploy/cluster/lab.hosts
```

Once the three are running, start the replica set from the infra machine. It needs every member up,
makes the infra machine the preferred primary and returns once there is a primary. On a cluster
whose replica set already exists, it only says so:

```bash
scripts/node.sh init infra deploy/cluster/lab.hosts
```

Then the infra machine:

```bash
scripts/node.sh up infra deploy/cluster/lab.hosts
```

Then every worker, each one with its own name:

```bash
scripts/node.sh up lab-2 deploy/cluster/lab.hosts
```

`up` returns once every container of the machine is healthy. On a worker, that includes its Consul
agent having joined the server. If the server cannot be reached, `up` fails after about 2 minutes.
A `data` machine that comes back after a fault only needs `up`: its member rejoins the replica set,
and an emptied one copies the data again from the others.

**Design B, restarting a stopped cluster with its data** (every machine `down`, volumes kept): a
shard member that already belongs to the cluster waits, when it starts, until a majority of the
config servers answers, and `data` and `up` wait for it. Started one machine after another, the
first one waits for config servers that are not up yet and fails after about 2 minutes. Run `data`
on every `data` and `rs1` machine **at the same time** (each one in its own terminal), then `up` as
usual; no `init`. A single machine that comes back while the others run is not affected.

## 5. Check it

```bash
scripts/node.sh status infra deploy/cluster/lab.hosts
```

- **Consul members:** every machine of the file must be `alive`. This also proves that the gossip's
  UDP gets through.
- **MongoDB replica set:** three members, one `PRIMARY` (normally the infra machine) and two
  `SECONDARY`, all `up`. `status` shows it on every `data` machine.
- **Search routing pool:** one `server <ip>:7000` line for every worker with the search role.
- `scripts/net_check.sh deploy/cluster/lab.hosts` now says `open` for every port.

## 6. Ingest and search

From the infra machine, submit books and wait for them:

```bash
scripts/node.sh control <infra machine> deploy/cluster/lab.hosts -- -ids 11,84
```

Search through the gateway from any machine. `X-Served-By` names the worker that answered:

```bash
curl -s -D - "http://<infra-ip>:7003/search?q=alice"
```

Check that the answers are the expected ones (`DECISIONS.md` #23). The file must match the sets
that are indexed (`smoke.json` for the smoke set alone); it exits with status 1 if any query differs:

```bash
scripts/node.sh control <infra machine> deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke.json
```

Other flags of `control` (`-from/-to`, `-discover`, `-retry-failed`) are in
[docs/control.md](docs/control.md).

Every `node.sh control` also saves its output in `dist/control/control-<UTC time>.txt` on the infra
machine. `collect.sh send` takes it off the lab with the rest of the run (section 7).

**Watching searches through a fault run by hand** (the experiment blocks use k6 instead). On the
infra machine, in a terminal of its own, before the fault, with the run's ID. It writes one line per
search (UTC start time, status, serving worker) into the run's folder, where `collect.sh send` takes
it; a search slower than 3 s is written as `000`. Stop it with Ctrl+C before `send`:

```bash
mkdir -p ~/boogle/results/<run_id> && while true; do curl -s -m 3 -o /dev/null -w "$(date -u +%T.%3N) %{http_code} %header{x-served-by}
" "http://localhost:7003/search?q=whale"; sleep 0.2; done | tee -a ~/boogle/results/<run_id>/searches.log
```

Launch every load of a fault run without `| grep`, so that an error shows on the screen
(`results/lab-2026-12-07-fault-a/README.md`).

## 7. Take the results off the lab

Do it at the end of every run, **before** `node.sh down`, which removes the containers and their
logs. The laptop cannot open connections into the lab network, so each machine sends its own files
to the laptop (`DECISIONS.md` #24):

- the laptop must be serving the bundle (`scripts/bundle.sh serve`), because the same server
  receives the files;
- the cluster file must have `RESULTS_URL=http://<laptop-ip>:8090/upload`.

Choose an ID for the run, such as `lab-2026-11-25-smoke`, and run this on every machine of the
run, each one with its own name:

```bash
scripts/collect.sh send lab-2026-11-25-smoke lab-2 deploy/cluster/lab.hosts
```

`send` refuses a machine name whose IP in the cluster file is not an address of the computer it
runs on: on 2026-12-07, `pc-1423` sent as `pc-1427` and overwrote three of its files. Check the
prompt (`entrar@pc-14XX`) before pasting.

`send` gathers these files into `dist/outbox/<run_id>/<machine>/`:

- the `docker logs` of every container of the machine;
- `status.txt` (`node.sh status`) and `collect.txt` (run, machine, bundle tag and commit);
- the files other scripts left in that machine's `results/<run_id>/`, such as the discovery trace;
- on the infra machine, every `node.sh control` output saved since the last `send`;
- `SHA256SUMS`, with the checksum of each of those files.

Then it uploads them to the laptop, `SHA256SUMS` last. The local copy stays: if the upload fails,
run `send` again, or copy the folder to a USB stick.

On the laptop, once every machine has sent:

```bash
scripts/collect.sh accept lab-2026-11-25-smoke
```

`accept` checks each machine's files against its `SHA256SUMS`. Then it moves them from
`dist/incoming/` to `results/<run_id>/<machine>/`. It moves nothing if a check fails or if one of
those folders already exists in `results/`, because a run folder is never overwritten. Then write
`results/<run_id>/README.md` (`results/lab-2026-11-18-phase1/README.md` is an example) and commit
the folder.

**From a USB stick:** copy each machine's `dist/outbox/<run_id>/<machine>/` into the laptop's
`dist/incoming/<run_id>/`, then run `accept` as above.

## 8. Stop

On each machine (workers first, infra last):

```bash
scripts/node.sh down lab-2 deploy/cluster/lab.hosts
```

`down` keeps the volumes (datamart, books, Consul state). On the lab machines everything is lost at
the next reboot anyway (`DECISIONS.md` #9).

## Rehearsing on one computer

`deploy/cluster/single-host.example.hosts` puts Design A in the lab's layout on one computer: the
infra machine, four workers (three of the five machines `data`) and the load generator `lg`, whose
mirror the crawlers download from. The machines use other ports (`port=`, `serf=`, `mongo=`), so
they can coexist. This tests the scripts, the LAN addressing and the replica set before a lab
session. **It never counts as distinct physical hosts.**

```bash
cp deploy/cluster/single-host.example.hosts deploy/cluster/single-host.hosts
```

Then edit `deploy/cluster/single-host.hosts` to put your LAN IP on every line, and run, with that
file, `scripts/node.sh data` on `infra`, `w1` and `w2`, `init infra`, and `up` on `infra`, `w1`,
`w2`, `w3`, `w4` and `lg`. Stop the local `docker compose` stack first (`docker compose stop`): it
uses the same host ports. A machine that held an older rehearsal keeps its volumes
(`boogle-infra_*`, `boogle-w1_*`…); remove them first, or the replica set keeps the old IPs.

Between the scaling configurations of the experiment (`DECISIONS.md` #28), `node.sh pause
<machine>` stops only that machine's worker and waits until Consul drops it (its MongoDB member,
Consul agent and sampler stay), and `node.sh resume <machine>` starts it again and waits until
every check of the machine passes, the loaded index included in Design A.

All the machines of a rehearsal share one `results/<run_id>/`. `scripts/collect.sh send` takes from
it only what belongs to the machine that sends: `fault-<machine>.txt` only from that machine, and
the block's files (`block.txt`, `k6-*`, `control-*`) only from the machine named in `block.txt`. So
the six sends of [the fifth session](#sending-the-results-of-a-run) work unchanged, and `runreport`
finds one `block.txt`. The single-host sums of CPU and memory count the same computer once per
machine, and a few searches fail with `dial: i/o timeout` from Docker Desktop: neither happens in
the lab.

Design B has its own file, `deploy/cluster/single-host-b.example.hosts` (copied to the ignored
`single-host-b.hosts`): the lab layout of its two shards and config servers on one computer, with
machines named `b-infra`, `b-w1`…`b-w4` and `b-lg` so that they never reuse the volumes of the
Design A rehearsal. Its header has the commands ([deploy/design-b](deploy/design-b/README.md)).

## The lab bundle

Built on the load-generator laptop from one git ref. In the lab that ref is the session's
`lab-YYYY-MM-DD` tag (`DECISIONS.md` #17). The images are built from the archived source of that
ref, not from the working tree, so the bundle is exactly what the tag says. Building also retags
the laptop's own `boogle-engine/*:latest` images.

```bash
scripts/bundle.sh build lab-2026-11-18
scripts/bundle.sh serve lab-2026-11-18
```

- `build` creates `dist/lab-2026-11-18/`:
  - `source.tar.gz`, the repository;
  - one `images/<name>.tar.gz` per image;
  - `mirror.tar.gz`, the book mirror (`corpus/mirror`) for the `loadgen` machine. `build` first
    checks it against the ref's `corpus/manifest.csv` and stops if a book is missing or differs;
  - `fetch.sh`;
  - `manifest.txt`, with the commit and, for each file, the kinds of machine that need it and its
    SHA-256.

  A worker machine downloads about 105 MB, plus about 300 MB of MongoDB on a `data` machine; the
  infra machine, also `data`, about 450 MB; the `loadgen` machine about 680 MB, books included. On
  a `data` machine, run `fetch.sh` with `infra,data` or `worker,data`.
- `serve` publishes the folder on port 8090 (`BUNDLE_PORT`) with an nginx container
  (`deploy/bundle/default.conf`). While it runs, the same server receives the results that
  `collect.sh send` uploads into `dist/incoming/` ([section 7](#7-take-the-results-off-the-lab)).
  It accepts nothing else: uploads only under `/upload/`, which cannot be listed or downloaded.
  On Windows, open that port and the book mirror's (8080) once, in a PowerShell run as
  administrator:

  ```powershell
  New-NetFirewallRule -DisplayName "Boogle bundle and mirror" -Direction Inbound -Protocol TCP -LocalPort 8080,8090 -Action Allow
  ```

On each lab machine:

```bash
curl -fsSO http://<laptop-ip>:8090/fetch.sh
bash fetch.sh http://<laptop-ip>:8090 worker
```

The last argument is the machine's kind: `none`, `infra`, `worker` or `loadgen` (the sixth
computer, `DECISIONS.md` #22). `none` only unpacks the code. `loadgen` also unpacks the book
mirror into `~/boogle/corpus/mirror`, which its mirror container serves.

`fetch.sh` does four things:
1. It checks every file against the manifest.
2. It unpacks the repository into `~/boogle`.
3. It copies the lab cluster files the bundle has (`lab.hosts`, and `lab-b.hosts` for Design B).
4. It loads only the images the machine's kind needs and, on `loadgen`, unpacks the book mirror.

Running it again fetches only what changed. If Docker is missing or needs `sudo`, it still unpacks
the code and exits with status 3.

To publish corrected cluster files once the IPs are known, fix `deploy/cluster/lab.hosts` (and
`lab-b.hosts`) on the laptop and copy them into the bundle. `hosts` copies every
`deploy/cluster/lab*.hosts`:

```bash
scripts/bundle.sh hosts lab-2026-11-18
```

Then run `fetch.sh` again on every machine.

**If the network between the laptop and the lab fails,** copy `dist/lab-2026-11-18/` to a USB
stick and give `fetch.sh` the folder instead of the URL:

```bash
bash /media/<user>/<stick>/lab-2026-11-18/fetch.sh /media/<user>/<stick>/lab-2026-11-18 worker
```

`scripts/bundle.sh stop` stops serving.

**If `build` stops at `saving <image>` with `does not provide the specified platform (linux/amd64)`,**
the laptop's copy of that third-party image is incomplete. It can still run containers, but it
lacks the downloaded layers that `docker save` exports, and `docker pull` reports it as up to date
without fetching them (seen on 2026-11-18 with `hashicorp/consul:2.0.4`, `DECISIONS.md` #21). Stop
anything that uses the image, remove it and build again, so that `build` downloads a complete copy:

```bash
docker image rm hashicorp/consul:2.0.4
scripts/bundle.sh build lab-2026-11-18
```

Never save that image without `--platform` to work around it: the file comes out with no layers
(about 1 KB), and `docker load` accepts it without any error.

## First lab session

The goal is in three levels. Each one is attempted only if the previous one worked.

### Before leaving home (Integrador)

1. Tag the `main` commit that will be deployed and push the tag (`DECISIONS.md` #17):

   ```bash
   git tag -a lab-2026-11-18 -m "lab deployment"
   ```

   ```bash
   git push origin lab-2026-11-18
   ```

2. Build the bundle on the load-generator laptop:

   ```bash
   scripts/bundle.sh build lab-2026-11-18
   ```

3. Copy `dist/lab-2026-11-18/` to a USB stick as well.
4. Check that the corpus mirror is complete (`corpus/README.md`).
5. Bring the laptop charger and an Ethernet cable or adapter.

### Level 1: inventory (closes the Phase 0 lab check)

1. Boot every lab machine into Linux and open a terminal.
2. On the laptop, start serving the bundle (`scripts/bundle.sh serve lab-2026-11-18`) and note the
   laptop's LAN IP (`ipconfig`). If the laptop is on Wi-Fi and the lab machines cannot reach it, try
   the cable, then the USB stick.
3. On each machine:

   ```bash
   curl -fsSO http://<laptop-ip>:8090/fetch.sh
   ```

   ```bash
   bash fetch.sh http://<laptop-ip>:8090 none
   ```

   ```bash
   ~/boogle/scripts/lab_inventory.sh
   ```

   Copy the last line into `docs/cluster/inventory.md`, which explains the rest of the columns.
4. Leave the reboot check (`DECISIONS.md` #9) for the end of the session: see
   [Before leaving](#before-leaving).

If no machine has a usable Docker, the session ends here: record the exact errors in the inventory
and in the `PLAN.md` Inbox.

### Level 2: the cluster (closes the Phase 1 "done when")

1. Choose the infra machine. On the laptop, write `deploy/cluster/lab.hosts` (start from
   `example.hosts`): the infra machine, at least 3 workers with `ingestion,indexing,search`,
   `MIRROR_URL=http://<laptop-ip>:8080` and `RESULTS_URL=http://<laptop-ip>:8090/upload`.
2. Publish the cluster file in the bundle:

   ```bash
   scripts/bundle.sh hosts lab-2026-11-18
   ```

3. Start the book mirror on the laptop:

   ```bash
   go run ./cmd/corpus serve -addr :8080
   ```

4. On each machine, run `fetch.sh` again with its kind:

   ```bash
   bash fetch.sh http://<laptop-ip>:8090 infra
   ```

   (`worker` on the worker machines.) Then `cd ~/boogle`.
5. On every machine, check the network:

   ```bash
   scripts/net_check.sh deploy/cluster/lab.hosts
   ```

6. Follow sections 4 to 6 of this runbook: `node.sh up` on the infra machine, then on each worker;
   check with `node.sh status`.
7. Ingest the smoke corpus and search through the gateway, from the infra machine:

   ```bash
   scripts/node.sh control <infra machine> deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

   These are the 20 books of the smoke set (`corpus/README.md`). Each book crosses physical
   machines: one worker ingests it, possibly another indexes it, and any search instance serves it.
   `grep "book_id=<id> "` in each worker's logs (`docker logs boogle-<machine>-worker-1`) shows
   which node did each step. Then check the 29 expected answers (section 6); each `query matches`
   line names the worker that answered in `served_by`:

   ```bash
   scripts/node.sh control <infra machine> deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke.json
   ```
8. Interchangeable workers: change one worker's roles in `lab.hosts` (for example to `search`
   only), publish it again with `bundle.sh hosts`, run `fetch.sh` and `node.sh up` on that machine,
   and show that its roles changed in `node.sh status`.
9. Take the results off the lab ([section 7](#7-take-the-results-off-the-lab)): `collect.sh send`
   on every machine, then `collect.sh accept` on the laptop.

### Level 3: if time is left

- `scripts/trace_discovery.sh` on the infra machine, with `NODE` and the three actions set for
  the lab (see the script's header).
- Time to load the base corpus (1,000 books) on the cluster.

### Before leaving

Plan as if everything on the lab machines were lost at the next reboot (`DECISIONS.md` #9). Take
each run's results off the lab as soon as the run ends ([section 7](#7-take-the-results-off-the-lab)),
before `node.sh down`. Commit them from the laptop with the inventory, and commit
`deploy/cluster/lab.hosts` with the session's tag. Stop serving the bundle (`scripts/bundle.sh
stop`) only after the last `accept`.

Only then, reboot one machine into Linux and check whether Docker is still installed
(`docker info`), and record the answer in the inventory (`DECISIONS.md` #9).

## Second lab session (2026-12-02)

Same five machines and roles as the first session: `pc-1427` is the infra machine and the other
four run `ingestion,indexing,search`. The draft `deploy/cluster/lab.hosts` already has them and
turns on the Design A automatic publication (`PUBLISH_QUIET=10s`, `DECISIONS.md` #25). Search still
reads MongoDB: the search instances do not load the snapshots yet.

Goals, in this order:
1. **Run `lab-2026-12-02-smoke`:** the parts of Phase 1 that never ran in the lab. These are
   taking the results off with `collect.sh`, checking the 29 expected answers through the gateway,
   and checking that the gateway's access log has every search.
2. **Run `lab-2026-12-02-base`:** the time to load the base set (1,000 books) on the cluster, on
   top of the smoke set. The publication rule runs during the load, so the worker logs also carry
   the time to export and publish a snapshot on this hardware.
3. **If time is left:** whether the lab machines accept SSH, and the reboot check
   (`DECISIONS.md` #9).

### Before leaving home (Integrador)

1. Tag the `main` commit and push the tag (`DECISIONS.md` #17):

   ```bash
   git tag -a lab-2026-12-02 -m "lab deployment"
   ```

   ```bash
   git push origin lab-2026-12-02
   ```

2. Build the bundle and copy `dist/lab-2026-12-02/` to a USB stick as well:

   ```bash
   scripts/bundle.sh build lab-2026-12-02
   ```

3. Check that the mirror has both sets (`go run ./cmd/corpus verify`): the base load downloads
   about 400 MB from it.
4. Bring the laptop charger and an Ethernet cable or adapter. The mirror runs on the laptop, so its
   network limits the base load: record whether it was on the cable or on the Wi-Fi.

### 1. Set up

1. Boot every lab machine into Linux. On the laptop, start the bundle server and the mirror, and
   note the laptop's LAN IP (`ipconfig`):

   ```bash
   scripts/bundle.sh serve lab-2026-12-02
   ```

   ```bash
   go run ./cmd/corpus serve -addr :8080
   ```

2. On each machine, fetch the bundle with its kind (`infra` on `pc-1427`, `worker` on the rest),
   then print its inventory line:

   ```bash
   curl -fsSO http://<laptop-ip>:8090/fetch.sh
   ```

   ```bash
   bash fetch.sh http://<laptop-ip>:8090 worker
   ```

   ```bash
   cd ~/boogle && scripts/lab_inventory.sh
   ```

3. Compare every IP with `deploy/cluster/lab.hosts`, including the laptop's in `MIRROR_URL` and
   `RESULTS_URL`. If any differs, fix the file on the laptop, publish it, and run `fetch.sh` again
   on every machine:

   ```bash
   scripts/bundle.sh hosts lab-2026-12-02
   ```

4. Check the network on every machine (`scripts/net_check.sh deploy/cluster/lab.hosts`), then start
   `pc-1427` and then each worker (sections 4 and 5):

   ```bash
   scripts/node.sh up pc-1427 deploy/cluster/lab.hosts
   ```

   `up` on a worker prints `publish_quiet=10s`. `node.sh status pc-1427` must show 5 members
   `alive` and 4 `server` lines in the routing pool.

### 2. Run `lab-2026-12-02-smoke`

1. On `pc-1427`, load the smoke set:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

2. About 10 s after the last book, one of the workers publishes snapshot 1 by itself: only one of
   the four logs `publication requested`, because they all submit the same task. On each worker:

   ```bash
   docker logs boogle-<machine>-worker-1 2>&1 | grep -E "publication requested|snapshot published"
   ```

3. Check the 29 expected answers through the gateway. The command must end with status 0:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke.json
   ```

4. Take the results off the lab (section 7): on every machine, with its own name,

   ```bash
   scripts/collect.sh send lab-2026-12-02-smoke <machine> deploy/cluster/lab.hosts
   ```

   and then, on the laptop, `scripts/collect.sh accept lab-2026-12-02-smoke`. **Do not run
   `node.sh down`:** the base set goes on top of the smoke set.

### 3. Run `lab-2026-12-02-base`

1. Write down the clock time, then load the base set from `pc-1427`:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "base" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

   `elapsed` and `books_per_second` in the `run finished` line are the load time. On Javier's
   laptop the base set alone took about 6 minutes (`DECISIONS.md` #7).
2. During the load the workers publish at most every 2 minutes (T_max). They publish once more
   10 s after the last book. Wait until one worker logs `snapshot published` with `books=1020`.
   Exporting the whole index took 51 s on the laptop, so it can take up to about 2 minutes after
   the load. Look with the `grep` of step 2.2.
3. Check the expected answers of both sets together:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke+base.json
   ```

4. Take the results off as in step 2.4, with the ID `lab-2026-12-02-base`.

### 4. If time is left

- **SSH between lab machines.** The discovery trace (`scripts/trace_discovery.sh`) and the Phase 4
  chaos scripts have to stop and start a worker from another machine. From `pc-1427`, check
  whether a worker accepts connections on port 22, and record the answer in the inventory:

  ```bash
  timeout 3 bash -c '</dev/tcp/10.22.146.88/22' && echo open || echo closed
  ```

- **The reboot check** of [Before leaving](#before-leaving), on a machine other than `pc-1416`.

### After the session (laptop, no lab time)

- Write `results/<run_id>/README.md` for both runs. Record:
  - the tag, the machines and their roles, and the clock times;
  - whether the laptop was on the cable or the Wi-Fi;
  - the `run finished` lines and the `-check-queries` result.

  Commit them with the inventory and the `lab.hosts` that was actually used.
- **Gateway access log:** every search must have its line. For the smoke run, at least the 29
  searches of `-check-queries`:

  ```bash
  grep -c '"GET /search' results/lab-2026-12-02-smoke/pc-1427/boogle-pc-1427-nginx-1.txt
  ```

- **Snapshot times on the lab hardware**, for the decision on the export speed (`DECISIONS.md` #25):

  ```bash
  grep -hE "publication requested|snapshot exported|snapshot published" results/lab-2026-12-02-base/pc-14*/boogle-*-worker-1.txt
  ```

## Third lab session (2026-12-07): Design A

Planned for Thursday 2026-12-03, it did not take place and moved to Monday 2026-12-07. The tag
`lab-2026-12-03` (commit `93f3915`) was created for it but never deployed: no run uses it, and it
stays where it is.

About 2 hours, outside the Wednesday slot. The goal is to run **Design A complete** on the five
machines, with the MongoDB replica set (`DECISIONS.md` #25, #26), and to collect its evidence:
- the node-by-task matrix;
- the discovery trace;
- a first one-node fault.

The cluster file `deploy/cluster/lab.hosts` has `DESIGN=a` and the three `data` machines:

| Machine | Kind | Roles | `data` | Runs |
|---|---|---|---|---|
| `pc-1427` | infra | – | yes | gateway, Consul server, Garage, MongoDB (preferred primary) |
| `pc-1424` | worker | ingestion, indexing, search | yes | worker, Consul agent, MongoDB |
| `pc-1423` | worker | ingestion, indexing, search | yes | worker, Consul agent, MongoDB |
| `pc-1415` | worker | ingestion, indexing, search | no | worker, Consul agent |
| `pc-1416` | worker | ingestion, indexing, search | no | worker, Consul agent |

### Before leaving home

1. Check that `corpus/expected/smoke+base+update.json` is in the repository: the answers with the
   three sets, used after the fault test. It is generated with
   `go run ./cmd/corpus expect -set smoke,base,update`.
2. The Integrador tags the `main` commit that moved this session to 2026-12-07 and pushes the tag.
   That commit is Design A as rehearsed, before any Design B change reaches `main`:

   ```bash
   git tag -a lab-2026-12-07 -m "lab deployment" <commit> && git push origin lab-2026-12-07
   ```

   Whoever takes the laptop to the lab builds the bundle from the tag and copies
   `dist/lab-2026-12-07/` to a USB stick:

   ```bash
   git fetch --tags && scripts/bundle.sh build lab-2026-12-07
   ```

3. Nothing to prepare for SSH: `pc-1427`'s key is copied to `pc-1416` by hand in step 4, because
   `entrar` has no password.
4. The tag exists since 2026-12-03: `git rev-parse --short 'lab-2026-12-07^{commit}'` must print
   `a94601c`. Build the bundle the day before: it takes several minutes. Its last line is
   `bundle ready: .../dist/lab-2026-12-07 (...), commit a94601c...`.
5. On the laptop that goes to the lab:
   - Docker Desktop running and Go installed (the mirror and `bundle.sh` need them);
   - the book mirror complete: `go run ./cmd/corpus verify` must report no difference (1,220
     books: smoke, base and update). If books are missing, unpack the team archive as
     `corpus/README.md` says and verify again;
   - the Windows firewall open on 8080 (mirror) and 8090 (bundle), once
     ([The lab bundle](#the-lab-bundle));
   - its charger and, if possible, an Ethernet cable: the laptop serves the bundle and the mirror,
     and receives the results.

### 1. Set up

1. On the laptop, check the IP (`ipconfig`, "Dirección IPv4" of the Wi-Fi or Ethernet adapter, not
   VirtualBox's `192.168.56.1`). If it is not the one in `MIRROR_URL` and `RESULTS_URL`, fix
   `deploy/cluster/lab.hosts`. Then serve the bundle, publish the cluster file, and start the mirror
   in a second terminal:

   ```bash
   scripts/bundle.sh serve lab-2026-12-07 && scripts/bundle.sh hosts lab-2026-12-07
   ```

   ```bash
   go run ./cmd/corpus serve -addr :8080
   ```

2. On every machine, remove the previous session's containers, volumes and networks
   ([section 4](#4-bring-the-cluster-up)).
3. On every machine, fetch the bundle with its kinds: `infra,data` on `pc-1427`, `worker,data` on
   `pc-1424` and `pc-1423`, `worker` on `pc-1415` and `pc-1416`. Then check its inventory line:

   ```bash
   cd ~ && curl -fsSO http://<laptop-ip>:8090/fetch.sh && bash fetch.sh http://<laptop-ip>:8090 worker,data
   ```

   ```bash
   cd ~/boogle && scripts/lab_inventory.sh | tail -1
   ```

4. From `pc-1427`, `scripts/net_check.sh deploy/cluster/lab.hosts`: every port must be `refused`,
   including `mongo:27017` on the three `data` machines.

### 2. Start Design A

1. On `pc-1427`, `pc-1424` and `pc-1423`, each with its own name, start its MongoDB member:

   ```bash
   scripts/node.sh data pc-1424 deploy/cluster/lab.hosts
   ```

2. On `pc-1427`, start the replica set. It must end with `primary: 10.22.146.91:27017`:

   ```bash
   scripts/node.sh init pc-1427 deploy/cluster/lab.hosts
   ```

3. `scripts/node.sh up pc-1427 deploy/cluster/lab.hosts`, then `up` on the four workers. Each one
   prints `design=a publish_quiet=10s publish_max_wait=2m search_index=snapshots`.
4. `scripts/node.sh status pc-1427 deploy/cluster/lab.hosts`:
   - five Consul members `alive`;
   - the replica set with one `PRIMARY` and two `SECONDARY`;
   - an **empty search routing pool**. That is expected in Design A: no instance is ready until the
     first snapshot is published.

### 3. Run `lab-2026-12-07-design-a`

1. Load the smoke set from `pc-1427`:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

2. About 10 s later one worker publishes snapshot 1. Within a few seconds every search instance
   loads it, and the routing pool fills with the four workers. On each worker:

   ```bash
   docker logs boogle-<machine>-worker-1 2>&1 | grep -E "publication requested|snapshot published|index snapshot loaded"
   ```

3. Check the answers through the gateway. Every line must say `index_version=1`:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke.json
   ```

4. Load the base set, then wait until every worker logs `index snapshot loaded snapshot_sequence=2
   ... books=1020` (about 40 s after the load ends):

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "base" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

5. Check the answers with both sets: 29 of 29, every line with `index_version=2`:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke+base.json
   ```

6. Take the results off with the ID `lab-2026-12-07-design-a`: `collect.sh send` on the five
   machines, then `collect.sh accept` on the laptop. On the laptop, the node-by-task matrix:

   ```bash
   scripts/node_task_matrix.sh results/lab-2026-12-07-design-a
   ```

### 4. Run `lab-2026-12-07-discovery-a`

Needs `pc-1427`'s SSH key on `pc-1416`. The `entrar` account has no password, and Fedora's SSH
refuses empty passwords, so `ssh-copy-id` cannot install it: the public key is copied by hand.
`pc-1427` serves it for two minutes from a folder that holds only the public part, and `pc-1416`
appends it to its `authorized_keys`.

On `pc-1427`:

```bash
[ -f ~/.ssh/id_ed25519 ] || ssh-keygen -t ed25519 -N "" -f ~/.ssh/id_ed25519
mkdir -p ~/pubkey && cp ~/.ssh/id_ed25519.pub ~/pubkey/ && (cd ~/pubkey && timeout 120 python3 -m http.server 8765)
```

While it serves, on `pc-1416`:

```bash
mkdir -p ~/.ssh && chmod 700 ~/.ssh
curl -fsS http://10.22.146.91:8765/id_ed25519.pub >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys
restorecon -R ~/.ssh 2>/dev/null || true
```

Back on `pc-1427` (Ctrl+C stops the server if it is still running):

```bash
ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new entrar@10.22.146.80 hostname
```

The last command must print `pc-1416` without asking anything. Then:

1. Take `pc-1416` out: on `pc-1416`, `scripts/node.sh down pc-1416 deploy/cluster/lab.hosts`.
2. On `pc-1427`, run the trace. It joins `pc-1416`, kills its worker, starts it again, and keeps
   searching through the gateway the whole time. In Design A, joining includes loading the
   published snapshot:

   ```bash
   NODE=pc-1416 RUN_ID=lab-2026-12-07-discovery-a COLLECT_COMPOSE_LOGS=0 \
   JOIN_CMD="ssh entrar@10.22.146.80 'cd ~/boogle && scripts/node.sh up pc-1416 deploy/cluster/lab.hosts'" \
   LEAVE_CMD="ssh entrar@10.22.146.80 docker kill boogle-pc-1416-worker-1" \
   RECOVER_CMD="ssh entrar@10.22.146.80 docker start boogle-pc-1416-worker-1" \
   scripts/trace_discovery.sh
   ```

3. `collect.sh send lab-2026-12-07-discovery-a <machine>` on the five machines, then `accept` on the
   laptop. The trace itself is in `pc-1427`'s folder.

If the key cannot be installed (for example, `curl` on `pc-1416` times out), skip this run: it
moves to the next session.

### 5. Run `lab-2026-12-07-fault-a` (a first one-node fault)

A rehearsal of the Phase 4 fault tests, done by hand. `pc-1415` (a worker without data, within the
declared limit) is killed in the middle of a load, while searches go on.

1. On `pc-1427`, start the update set (200 books):

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "update" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

2. When its progress line passes `indexed=50`, on `pc-1415` (write down the time):

   ```bash
   date -u +%T; docker kill boogle-pc-1415-worker-1 boogle-pc-1415-consul-1
   ```

3. The load must still end with `indexed=200 failed=0`. The tasks `pc-1415` held are claimed again
   by the other workers after their 30 s lease. A new snapshot (`snapshot_sequence=3`) is published.
4. Check the answers with the three sets: 29 of 29, served by the three remaining workers:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab.hosts -- -check-queries /usr/share/boogle/expected/smoke+base+update.json
   ```

5. Bring `pc-1415` back (`scripts/node.sh up pc-1415 deploy/cluster/lab.hosts`). It loads the
   current snapshot and rejoins the routing pool (`node.sh status pc-1427`).
6. `collect.sh send lab-2026-12-07-fault-a <machine>` on the five machines, then `accept` on the
   laptop.

### 6. The machines' clocks (for Design B, 2 minutes)

Design B times the task-list leases through each machine's `mongos`, so the clock offset between
the machines matters (`DECISIONS.md` #3). At any moment of the session, on each of the five
machines:

```bash
hostname; date -u +%T.%N; chronyc tracking | grep -E 'Reference ID|System time|Leap status'
```

If `chronyc` does not answer, `timedatectl | grep -iE 'synchronized|NTP'` will do. Copy the five
outputs, with the date, into `docs/cluster/inventory.md`. `System time` is each clock's offset
from its time server: milliseconds are harmless for 30 s leases.

### Before leaving

`node.sh down` on the four workers and then on `pc-1427`, after the last `accept`. Then
`scripts/bundle.sh stop` on the laptop.

### After the session

1. Every `collect.sh accept` leaves `results/<run_id>/` on the laptop and asks for its
   `README.md`: what ran, with which tag and commit, the time of the fault and what came out.
   Write it for the three runs.
2. `git pull`, then commit the three new folders of `results/` and `docs/cluster/inventory.md`
   straight to `main`: the only paths Laboratorio commits (`CLAUDE.md` §6).
3. Anything that failed goes to the Inbox of `PLAN.md`: date, who, which step and the exact error.
   No code is patched.
4. Tell the Integrador which runs worked and the key figures: 29 of 29, `indexed=200 failed=0`,
   the time of the fault.
5. The same morning, the [fourth session](#fourth-lab-session-2026-12-07-after-the-third-design-b)
   follows with Design B: the five machines stay booted in Linux.

### If something fails

- **The machines cannot reach the laptop** (`fetch.sh` or `net_check.sh` fail): check the IP and
  the firewall. Otherwise use the USB stick, `bash fetch.sh /path/to/lab-2026-12-07 <kind>`, and
  carry each machine's `dist/outbox/<run_id>/<machine>/` on it to the laptop's
  `dist/incoming/<run_id>/<machine>/`, then `accept` as usual.
- **The SSH key cannot be installed:** skip `discovery-a`, note it in the Inbox. It moves to the
  next session.
- **A check is not 29 of 29, or a load ends with `failed` above 0:** do not rerun blindly. Run
  `collect.sh send` anyway, note it in the Inbox and tell the Integrador.
- **Time runs out:** the order is `design-a`, then `fault-a`, then `discovery-a`, then the clocks.
- The tag `lab-2026-12-07` is never moved or deleted, and run IDs carry the real date.

## Fourth lab session (2026-12-07, after the third): Design B

About an hour, 1.5–2 hours with margin, the same morning as the
[third session](#third-lab-session-2026-12-07-design-a), right after it (`PLAN.md`). The goal is to
run **Design B complete** on the same five machines: the index split by term between two shards,
each a replica set of three members (`DECISIONS.md` #3). Its evidence:
- where each half of the index lives;
- the clocks of the five machines;
- the node-by-task matrix;
- the discovery trace;
- a first one-node fault, on the primary of a shard.

The cluster file is `deploy/cluster/lab-b.hosts` (`DESIGN=b`):

| Machine | Kind | Roles | `data` | `rs1` | Runs |
|---|---|---|---|---|---|
| `pc-1427` | infra | – | yes | yes | gateway, Consul server, Garage, `mongos`, member of `boogle` (preferred primary), of `boogle-rs1` and of `boogle-config` |
| `pc-1424` | worker | ingestion, indexing, search | yes | no | worker, Consul agent, `mongos`, member of `boogle` and of `boogle-config` |
| `pc-1423` | worker | ingestion, indexing, search | yes | no | worker, Consul agent, `mongos`, member of `boogle` and of `boogle-config` |
| `pc-1415` | worker | ingestion, indexing, search | no | yes | worker, Consul agent, `mongos`, member of `boogle-rs1` (preferred primary) |
| `pc-1416` | worker | ingestion, indexing, search | no | yes | worker, Consul agent, `mongos`, member of `boogle-rs1` |

Every postings collection is split at the term `lentement`: the terms before it live on `boogle`
(`pc-1427`, `pc-1424`, `pc-1423`), the rest on `boogle-rs1` (`pc-1427`, `pc-1415`, `pc-1416`).

### Before leaving home

1. Check that `corpus/expected/smoke.json`, `smoke+base.json` and `smoke+base+update.json` are in
   the repository.
2. The Integrador tags the `main` commit with Design B as rehearsed and pushes the tag. Whoever
   takes the laptop builds the bundle from the tag (never from `main`) and copies
   `dist/lab-2026-12-07-2/` to a USB stick:

   ```bash
   git tag -a lab-2026-12-07-2 -m "lab deployment" <commit> && git push origin lab-2026-12-07-2
   ```

   ```bash
   git fetch --tags && scripts/bundle.sh build lab-2026-12-07-2
   ```

3. The discovery trace needs `pc-1427`'s SSH key on `pc-1416`, installed in the third session that
   same morning. Only if that step was skipped, copy it by hand as there
   ([its step 4](#4-run-lab-2026-12-07-discovery-a)).

### 1. Set up

Start only after the third session's last `accept`: its "Before leaving" brought every machine
down and stopped the bundle server. Step 2 then removes Design A's volumes, which is safe because
its results are already on the laptop. If the mirror is still running from the third session,
leave it running and skip the mirror command below.

1. On the laptop, check the IP (`ipconfig`). If it is not the one in `MIRROR_URL` and
   `RESULTS_URL`, fix `deploy/cluster/lab-b.hosts`. Then serve the bundle, publish the cluster
   files, and start the mirror in a second terminal:

   ```bash
   scripts/bundle.sh serve lab-2026-12-07-2 && scripts/bundle.sh hosts lab-2026-12-07-2
   ```

   ```bash
   go run ./cmd/corpus serve -addr :8080
   ```

2. On every machine, remove the previous session's containers, volumes and networks
   ([section 4](#4-bring-the-cluster-up)).
3. On every machine, fetch the bundle. **All five need the MongoDB image**: `infra,data` on
   `pc-1427`, `worker,data` on the four workers (`pc-1415` and `pc-1416` for `boogle-rs1`). Then
   check its inventory line:

   ```bash
   cd ~ && curl -fsSO http://<laptop-ip>:8090/fetch.sh && bash fetch.sh http://<laptop-ip>:8090 worker,data
   ```

   ```bash
   cd ~/boogle && scripts/lab_inventory.sh | tail -1
   ```

4. From `pc-1427`, `scripts/net_check.sh deploy/cluster/lab-b.hosts`: every port must be `refused`,
   including `mongo:27017` and `mongo-config:27019` on the three `data` machines and
   `mongo-rs1:27018` on the three `rs1` machines.

### 2. Start Design B

1. On every machine, each with its own name, start its MongoDB members (`pc-1424` and `pc-1423`
   start two, `pc-1415` and `pc-1416` one, `pc-1427` three):

   ```bash
   scripts/node.sh data pc-1424 deploy/cluster/lab-b.hosts
   ```

2. On `pc-1427`, start the sharded cluster. It initiates `boogle-config`, `boogle` and
   `boogle-rs1`, waits for each primary, adds the two shards with their zones and turns the
   balancer off. It must end with `balancer enabled: false` (about a minute):

   ```bash
   scripts/node.sh init pc-1427 deploy/cluster/lab-b.hosts
   ```

3. `scripts/node.sh up pc-1427 deploy/cluster/lab-b.hosts`, then `up` on the four workers. Each one
   prints `design=b ... search_index=datamart` and `postings_split_term=lentement`.
4. `scripts/node.sh status pc-1427 deploy/cluster/lab-b.hosts`:
   - five Consul members `alive`;
   - the three replica sets, each with one `PRIMARY` and two `SECONDARY`. `boogle-rs1` moves its
     primary to `pc-1415` (`10.22.146.79:27018`) within a minute of `up`;
   - the shards `boogle` (`zones=postings-lower`) and `boogle-rs1` (`zones=postings-upper`), and
     `balancer: false`;
   - under "Index placement", `boogle.postings_v1` with the chunk `MinKey -> lentement on boogle`
     and the chunk `lentement -> MaxKey on boogle-rs1`;
   - under "Clocks", one line per shard member with its `offset_ms` against `pc-1427`. **Write the
     largest one down**: it is the clock difference between the machines (the leases of the task
     list, `DECISIONS.md` #16, assume it is far below their 30 s);
   - the **search routing pool with the four workers**. Unlike Design A, an empty index is already
     servable: every instance is ready as soon as both shards can be read.

### 3. Run `lab-2026-12-07-design-b`

1. Load the smoke set from `pc-1427`:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

2. Check the answers through the gateway: 29 of 29. There is no snapshot to wait for: a book is
   searchable as soon as its indexer publishes it (`DECISIONS.md` #3, visibility rule):

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -check-queries /usr/share/boogle/expected/smoke.json
   ```

3. Load the base set, then check the answers with both sets (29 of 29):

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "base" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -check-queries /usr/share/boogle/expected/smoke+base.json
   ```

4. `scripts/node.sh status pc-1427 deploy/cluster/lab-b.hosts`: under "Index placement", the
   postings of each shard, about half each.
5. Take the results off with the ID `lab-2026-12-07-design-b`: `collect.sh send` on the five
   machines, then `collect.sh accept` on the laptop. On the laptop, the node-by-task matrix:

   ```bash
   scripts/node_task_matrix.sh results/lab-2026-12-07-design-b
   ```

### 4. Run `lab-2026-12-07-discovery-b`

1. Check the SSH key: on `pc-1427`, this must print `pc-1416` without asking anything.

   ```bash
   ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new entrar@10.22.146.80 hostname
   ```

2. Take `pc-1416`'s worker out, keeping its MongoDB member and its `mongos` (the trace is about
   the search instance, not the shard). On `pc-1416`:

   ```bash
   docker rm -f boogle-pc-1416-worker-1
   ```

3. On `pc-1427`, run the trace. It joins `pc-1416`'s worker again, kills it, starts it again, and
   keeps searching through the gateway the whole time:

   ```bash
   NODE=pc-1416 RUN_ID=lab-2026-12-07-discovery-b COLLECT_COMPOSE_LOGS=0 \
   JOIN_CMD="ssh entrar@10.22.146.80 'cd ~/boogle && scripts/node.sh up pc-1416 deploy/cluster/lab-b.hosts'" \
   LEAVE_CMD="ssh entrar@10.22.146.80 docker kill boogle-pc-1416-worker-1" \
   RECOVER_CMD="ssh entrar@10.22.146.80 docker start boogle-pc-1416-worker-1" \
   scripts/trace_discovery.sh
   ```

4. `collect.sh send lab-2026-12-07-discovery-b <machine>` on the five machines, then `accept` on the
   laptop. The trace itself is in `pc-1427`'s folder.

### 5. Run `lab-2026-12-07-fault-b` (a first one-node fault)

`pc-1415` loses every container in the middle of a load, while searches go on. It is within the
declared limit, and in Design B it is the interesting machine: a search worker **and** the
primary of `boogle-rs1`.

1. On `pc-1427`, start the update set (200 books):

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -ids "$(awk -F, 'NR > 1 && $1 == "update" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

2. When its progress line passes `indexed=50`, on `pc-1415` (write down the time):

   ```bash
   date -u +%T; docker kill $(docker ps -q --filter name=boogle-pc-1415-)
   ```

3. `boogle-rs1` elects another primary (`pc-1427` or `pc-1416`) within seconds, and searches keep
   answering `200`. The tasks `pc-1415` held are claimed again by the other workers once their 30 s
   lease runs out (`attempt=2` in their logs). The load must still end with `indexed=200 failed=0`.
4. Check the answers with the three sets: 29 of 29, served by the three remaining workers:

   ```bash
   scripts/node.sh control pc-1427 deploy/cluster/lab-b.hosts -- -check-queries /usr/share/boogle/expected/smoke+base+update.json
   ```

5. Bring `pc-1415` back (`scripts/node.sh up pc-1415 deploy/cluster/lab-b.hosts`). Its member
   catches up and takes the primary of `boogle-rs1` back, and its worker rejoins the routing pool
   (`node.sh status pc-1427`).
6. `collect.sh send lab-2026-12-07-fault-b <machine>` on the five machines, then `accept` on the
   laptop.

### Before leaving

`node.sh down` on the four workers and then on `pc-1427`, after the last `accept`. Then
`scripts/bundle.sh stop` on the laptop.

## Rehearsal lab session (2026-12-09): the sixth computer and the client levels

Wednesday 2026-12-09, 12:30–16:30. The Integrador of the moment (Tomás or Javier) leads it with
Claude, and every other member runs one machine (L4 in `PLAN.md`, `DECISIONS.md` #27). It
rehearses the Thursday session ([Fifth lab session](#fifth-lab-session-2026-12-10-the-experiments))
on Design A only, with tag `lab-2026-12-09`, and leaves four things done:
- the sixth computer (`loadgen`, `DECISIONS.md` #22) set up and serving the book mirror;
- the **client levels** for Thursday, from one short scaling block (#28, point 5);
- the "Threads per worker (§2.1)" table in a block's `summary.md`, its first lab evidence;
- the one-machine fault of Design A **with ingestion and indexing running** (§5.1), which
  `lab-2026-12-07-fault-a` did with searches only.

The steps are the ones of the Thursday section, with `lab-2026-12-09` in the tag and run IDs. The
batches `scaling-1` and `fault-1` are used here and again on Thursday: Thursday starts from empty
volumes, so they are new books there.

| Run ID | What | About |
|---|---|---|
| `lab-2026-12-09-a-load` | Smoke and base loads, then the 29 expected answers | 15 min |
| `lab-2026-12-09-a-levels` | One scaling block at C4, one repetition of six client levels | 10 min |
| `lab-2026-12-09-a-f1` | Fault F1 (`pc-1424`) with the batch `fault-1` | 12 min |

**The room is ours until 16:30 sharp: a class starts then.** Planned times, from the sessions of
2026-12-07 (start-up to deployed: 32 min; deploy, load and check: 24 min; a fault run: 11–17 min):

| Time | Step | Hard limit |
|---|---|---|
| 12:30–13:15 | Steps 1 and 2: the sixth computer, fetch on six machines, Design A up | — |
| 13:15–13:45 | Step 3, `lab-2026-12-09-a-load`, sent and accepted | — |
| 13:45–14:15 | Step 4, `lab-2026-12-09-a-levels`, sent, accepted and read | — |
| 14:15–14:45 | Step 5, `lab-2026-12-09-a-f1`, sent and accepted | do not start it after 15:30 |
| 14:45–15:45 | Step 6, only if everything before went well | do not start the switch to B after 15:15 |
| by 16:15 | `node.sh down` everywhere, `bundle.sh stop`, room left as found | 16:30 |

The required part (steps 1–5) ends around 14:45, so there are about 1 h 45 min of margin. If a
step runs late, skip step 6. Steps 4 and 5 matter more than anything else of the session.

### Before leaving home

1. The Integrador has pushed the tag `lab-2026-12-09` (L3 in `PLAN.md`). On the laptop that goes to
   the lab, build the bundle and copy `dist/lab-2026-12-09/` to a USB stick:

   ```bash
   git fetch --tags && scripts/bundle.sh build lab-2026-12-09
   ```

2. Docker Desktop running on the laptop, its Windows firewall open on 8090, and Go installed
   (`cmd/runreport` runs on the laptop during the session).

### 1. The sixth computer

1. Pick a lab computer that is not one of the five of the cluster files. Boot it into Linux and
   note its name and address:

   ```bash
   hostname; ip -4 addr | grep inet
   ```

2. On the laptop, in **both** `deploy/cluster/lab.hosts` and `deploy/cluster/lab-b.hosts`:
   - delete the `MIRROR_URL=` line: without it the crawlers download from the sixth computer's
     mirror;
   - check that the IP in `RESULTS_URL` is the laptop's current one (`ipconfig`);
   - add the sixth computer's line at the end, with its own name and IP:

     ```
     <name>    <ip>    loadgen  -
     ```

   Write the computer, its IP and its kind in `docs/cluster/inventory.md`.
3. On the laptop, serve the bundle and publish the cluster files:

   ```bash
   scripts/bundle.sh serve lab-2026-12-09 && scripts/bundle.sh hosts lab-2026-12-09
   ```

### 2. Set up and start Design A

Follow the Thursday section, [step 1](#1-set-up-once-for-both-designs) and
[Design A, steps 1 and 2](#2-design-a), with `lab-2026-12-09` instead of `lab-2026-12-10`:
- clean the previous session's containers, volumes and networks on the six machines;
- fetch with the kinds of its first table: `loadgen` on the sixth computer;
- set `M`, `LG` and `F` in every terminal, and note the six clocks;
- start Design A and check it: `net_check.sh` on the sixth computer shows every port `open`,
  the mirror ports included, and `node.sh status` shows six Consul members `alive`.

On each worker, the line that gives the thread counts must be there:

```bash
docker logs boogle-$M-worker-1 2>&1 | grep "concurrency"
```

If it is missing, the bundle is older than `31d007e`: stop and tell the Integrador.

### 3. Run `lab-2026-12-09-a-load`

Thursday's [Design A, step 3](#2-design-a): the smoke load, the base load, wait for snapshot 2 on
the four workers, then the check, 29 of 29. **If it is not 29 of 29, stop.** Then
[send the results](#sending-the-results-of-a-run) as `lab-2026-12-09-a-load`.

### 4. Run `lab-2026-12-09-a-levels`

One scaling block at C4, the four workers up, with one repetition and two levels more than the
default:

```bash
LEVELS=1,25,100,200,400,800 REPETITIONS=1 scripts/block.sh scaling lab-2026-12-09-a-levels $LG scaling-1 $F
```

[Send](#sending-the-results-of-a-run) from all six and `accept`. Then, on the laptop:

```bash
go run ./cmd/runreport results/lab-2026-12-09-a-levels
```

In `results/lab-2026-12-09-a-levels/summary.md`:
- **"Threads per worker (§2.1)"** lists the four workers. If it does not, tell the Integrador: it is
  the only lab evidence of thread counts (§2.1).
- **"Scaling levels (§4.2)"** gives the successful searches per second and the p95 of each level.
  The cluster is **saturated** at the first level where the p95 goes above 500 ms, the errors reach
  1 % (the limits of the guaranteed capacity, #28 point 4), or the searches per second grow less
  than 10 % over the previous level.

Thursday keeps four levels, so its time budget does not change:
- saturated at 200 or before: `1,25,100,200`, the default;
- saturated at 400: `1,25,200,400`;
- saturated at 800, or not at all: `1,25,400,800`.

The Integrador writes the chosen levels and the run that supports them in `DECISIONS.md` #28.

### 5. Run `lab-2026-12-09-a-f1`

Thursday's fault F1, the same command with this session's run ID. One person sits at `pc-1424` and
runs the command `block.sh` prints, at once:

```bash
scripts/block.sh fault lab-2026-12-09-a-f1 $LG fault-1 pc-1424 $F
```

Then [send](#sending-the-results-of-a-run) from all six and `accept`, and
`go run ./cmd/runreport results/lab-2026-12-09-a-f1`. Its `summary.md` must show tasks taken over
("Integrity (§5.3)") and the gateway's routing changes. If the block ends with `WARNING: no task was
in flight on the failed machines`, run it again once as `lab-2026-12-09-a-f1-2`.

### 6. If time is left

Each of these rehearses a Thursday step never done in the lab. None of them is required.
1. **Pause and resume**, the step between scaling configurations: on `pc-1424`,
   `scripts/node.sh pause $M $F`, then `node.sh status pc-1427 $F` on `pc-1427` shows three
   workers in the routing pool; then `scripts/node.sh resume $M $F` on `pc-1424`, and four again.
2. **The switch to Design B and its load**, to time it: Thursday's
   [step 3](#3-switch-to-design-b) and [Design B, steps 1–3](#4-design-b), as
   `lab-2026-12-09-b-load`. Write down how long the switch took.
3. **The video tools** (`docs/video_script.md`), during any step, on the sixth computer and on
   `pc-1427`: record 30 s of screen with Fedora's screen recorder, and copy the file to the USB
   stick. If there is no recorder, the video is filmed with a phone; tell Alejandro and Carlos.

### Before leaving and after the session

As on Thursday: [before leaving](#before-leaving-3) and [after the session](#after-the-session-1),
with these runs. On top of that:
- copy the session's `lab.hosts` (and `lab-b.hosts` if Design B ran) into each run's folder, as
  `results/lab-2026-12-07-design-a/` has it: the record of what ran. The Integrador commits the
  sixth computer's line in `deploy/cluster/` (L5 in `PLAN.md`; `CLAUDE.md` §6);
- write in the Inbox of `PLAN.md` the levels measured, the time each step took, and anything that
  failed, with the exact error.

The tag `lab-2026-12-09` is never moved or deleted.

## Fifth lab session (2026-12-10): the experiments

Thursday 2026-12-10, 14:30–18:30 sharp: a class uses the room from 18:30 and its computers are
restarted, so nothing can be left running. What does not fit goes to the
[reserve session on Friday 11](#reserve-lab-session-2026-12-11-what-thursday-left), from 12:30.
The Integrador of the moment leads it with Claude, and every other member runs one machine
(`DECISIONS.md` #27). The goal
is the paired comparison of `DECISIONS.md` #28 in both designs, plus the video (P4 in `PLAN.md`):
- the base load and its check;
- four scaling configurations, from C4 down to the base;
- the faults F1, F2 and F3;
- the integrity reconciliations.

Each block is **one command on the sixth computer**, the load generator (`loadgen`,
`DECISIONS.md` #22). It runs k6, `control` and the probe, and serves the book mirror. Its results
leave the lab as soon as the block ends.

| Machine | Design A (`lab.hosts`) | Design B (`lab-b.hosts`) | `fetch.sh` kind |
|---|---|---|---|
| `pc-1427` | infra, `data` | infra, `data`, `rs1` | `infra,data` |
| `pc-1424` | worker, `data` | worker, `data` | `worker,data` |
| `pc-1423` | worker, `data` | worker, `data` | `worker,data` |
| `pc-1415` | worker | worker, `rs1` | `worker,data` |
| `pc-1416` | worker | worker, `rs1` | `worker,data` |
| sixth computer | `loadgen` | `loadgen` | `loadgen` |

`pc-1415` and `pc-1416` fetch `worker,data` so that the MongoDB image is already there for Design
B.

| Configuration | Workers | Paused before it | Update batch |
|---|---|---|---|
| C4 | `pc-1424`, `pc-1423`, `pc-1415`, `pc-1416` | — | `scaling-1` |
| C3 | `pc-1423`, `pc-1415`, `pc-1416` | `pc-1424` | `scaling-2` |
| C2 | `pc-1415`, `pc-1416` | `pc-1423` | `scaling-3` |
| Base | `pc-1416` | `pc-1415` | `scaling-4` |

| Fault | Machines killed together | Update batch | A (limit 3) | B (limit 2) |
|---|---|---|---|---|
| F1 | `pc-1424` | `fault-1` | within | within |
| F2 | `pc-1424`, `pc-1416` | `fault-2` | within | at the limit |
| F3 | `pc-1424`, `pc-1415`, `pc-1416` | `fault-3` | within | limit test: `boogle-rs1` loses its majority |

Run IDs: `lab-2026-12-10-<design>-<step>`, with step `load`, `c4`, `c3`, `c2`, `base`, `f1`, `f2` or
`f3`. Example: `lab-2026-12-10-a-c3`. A rerun adds `-2`.

**The plan is one queue, in this order.** The times assume 16 min per block, as measured in the
rehearsal of 2026-12-09: the block, the pause or resume before it, the minute of wait and the
sends (`DECISIONS.md` #28, "Ensayo del 2026-12-09"). Design B goes C4, C2, F1 first, the most
important runs of #28.

| # | Planned | Run | Before it |
|---|---|---|---|
| 1 | 14:30–14:55 | Set up and start Design A ([1](#1-set-up-once-for-both-designs), [2.1–2.2](#2-design-a)) | — |
| 2 | 14:55–15:07 | `a-load` | — |
| 3 | 15:07–15:23 | `a-c4` (`scaling-1`) | — |
| 4 | 15:23–15:39 | `a-c3` (`scaling-2`) | pause `pc-1424` |
| 5 | 15:39–15:55 | `a-c2` (`scaling-3`) | pause `pc-1423` |
| 6 | 15:55–16:11 | `a-base` (`scaling-4`) | pause `pc-1415` |
| 7 | 16:11–16:27 | `a-f1` (`fault-1`) | resume `pc-1415`, `pc-1423`, `pc-1424` |
| 8 | 16:27–16:43 | `a-f2` (`fault-2`) | — |
| 9 | 16:43–16:59 | `a-f3` (`fault-3`), then the final check ([2.8](#2-design-a)) | — |
| 10 | 16:59–17:21 | Switch to B, start it, `b-load` ([3](#3-switch-to-design-b), [4.1–4.3](#4-design-b)) | — |
| 11 | 17:21–17:37 | `b-c4` (`scaling-1`) | — |
| 12 | 17:37–17:53 | `b-c2` (`scaling-3`) | pause `pc-1424` and `pc-1423` |
| 13 | 17:53–18:09 | `b-f1` (`fault-1`) | resume `pc-1424` and `pc-1423` |
| 14 | 18:09–18:25 | `b-c3` (`scaling-2`) | pause `pc-1424` |
| 15 | 18:25–18:41 | `b-base` (`scaling-4`) | pause `pc-1423` and `pc-1415` |
| 16 | 18:41–18:57 | `b-f2` (`fault-2`) | resume `pc-1415`, `pc-1423`, `pc-1424` |
| 17 | 18:57–19:13 | `b-f3` (`fault-3`), then the final check ([4.5](#4-design-b)) | — |

Rules:
- **No block starts after 17:58**, and **everything is down by 18:15**
  ([Before leaving](#before-leaving-3)).
  If the blocks go faster than planned, the queue simply goes further.
- A run that must be repeated (`<run_id>-2`) is repeated at once only if it can still start by
  17:58; otherwise it goes to Friday.
- **At the 2026-12-09 pace, the queue reaches #13 (`b-f1`).** Friday then runs `b-c3`, `b-base`,
  `b-f2` and `b-f3`, and any repeat. The Integrador writes in the Inbox which numbers are left.

### Before leaving home

1. The Integrador has tagged the commit to deploy as `lab-2026-12-10` (L5 in `PLAN.md`). The tag
   includes the cluster files with the sixth computer, `pc-1426`, as `loadgen`, and no
   `MIRROR_URL`. The client levels are the default ones, `1,25,100,200`: Wednesday's check
   (`lab-2026-12-09-a-levels`, #28) saturated at 200 clients, so no `LEVELS` is given.
2. On the laptop that goes to the lab, build the bundle. It checks the book mirror first and stops
   if a book is missing (`corpus/README.md`), then copy `dist/lab-2026-12-10/` to a USB stick:

   ```bash
   git fetch --tags && scripts/bundle.sh build lab-2026-12-10
   ```

3. Docker Desktop running on the laptop. Its Windows firewall open on 8090 (the bundle and the
   results). The laptop no longer serves the mirror: the sixth computer does.
4. Agree who sits at which machine. During F2 and F3, one person per failed machine runs the
   command `block.sh` prints. The others watch the loadgen terminal.
5. The video is recorded during these runs: Alejandro and Carlos follow `docs/video_script.md`,
   which says which step each scene comes from. On `pc-1427`, `scripts/watch_gateway.sh pc-1427`
   shows the searches each instance serves, second by second; it only reads the gateway's log.

### 1. Set up (once, for both designs)

1. On the laptop, check the IP. It must be the one in `RESULTS_URL` in `lab.hosts` and
   `lab-b.hosts`; if not, fix both and `bundle.sh hosts`. Then serve:

   ```bash
   scripts/bundle.sh serve lab-2026-12-10 && scripts/bundle.sh hosts lab-2026-12-10
   ```

2. On every machine, the sixth computer included, remove the previous session's Boogle containers,
   volumes and networks ([section 4](#4-bring-the-cluster-up)). Then fetch the bundle with the kind
   in the first table:

   ```bash
   cd ~ && curl -fsSO http://<laptop-ip>:8090/fetch.sh && bash fetch.sh http://<laptop-ip>:8090 worker,data
   ```

3. In **every terminal** of every machine, set the three names once. `M` is that machine's own
   name; `LG` is the sixth computer's name, as in the cluster file. A new terminal needs the line
   again (`echo $M $LG $F` shows them):

   ```bash
   cd ~/boogle && export M=$(hostname -s) LG=pc-1426 F=deploy/cluster/lab.hosts
   ```

4. On each of the six machines, the clock, for `clocks.txt` later. Copy the six outputs into
   `docs/cluster/inventory.md`:

   ```bash
   hostname; date -u +%T.%N; chronyc tracking | grep -E 'Reference ID|System time|Leap status'
   ```

### 2. Design A

1. **Start it.** On `pc-1427`, `pc-1424` and `pc-1423`: `scripts/node.sh data $M $F`. Then on
   `pc-1427`: `scripts/node.sh init $M $F`, which ends with `primary: 10.22.146.91:27017`. Then
   `scripts/node.sh up $M $F` on `pc-1427`, the four workers and the sixth computer, in that
   order.
2. **Check it.** On the sixth computer, `scripts/net_check.sh $F`: every port `open`. Then
   `scripts/node.sh status $M $F`: six Consul members `alive`.
3. **`lab-2026-12-10-a-load`, the base load.** On the sixth computer, load the smoke set, then the
   base set. Its `run finished` line gives the ingestion rate (`books_per_second`):

   ```bash
   scripts/node.sh control $LG $F -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

   ```bash
   scripts/node.sh control $LG $F -- -ids "$(awk -F, 'NR > 1 && $1 == "base" { print $2 }' corpus/manifest.csv | paste -sd, -)"
   ```

   About 40 s after the base load ends, every worker loads snapshot 2 with 1020 books (`docker logs
   boogle-$M-worker-1 2>&1 | grep "index snapshot loaded"` on each worker). Then the check: 29 of
   29, every line with `index_version=2`. **If it is not 29 of 29, stop: the run is not valid** (#28,
   phase 2). Tell the Integrador.

   ```bash
   scripts/node.sh control $LG $F -- -check-queries /usr/share/boogle/expected/smoke+base.json
   ```

   Then [send the results](#sending-the-results-of-a-run) as `lab-2026-12-10-a-load`.
4. **`lab-2026-12-10-a-c4`.** On the sixth computer. It runs 20 s of warm-up, 3 repetitions of the
   four levels, then the batch `scaling-1` at 25 clients, about 10 min:

   ```bash
   scripts/block.sh scaling lab-2026-12-10-a-c4 $LG scaling-1 $F
   ```

   It ends by sending the sixth computer's results. Then [send from all six](#sending-the-results-of-a-run).
5. **C3, C2 and the base.** Before each block, pause one worker **on that worker**:
   `scripts/node.sh pause $M $F`. It stops only the worker; its MongoDB member stays. It returns
   once Consul has dropped it. Then run the block on the sixth computer, and send:

   | Pause, on that machine | Then, on the sixth computer |
   |---|---|
   | `pc-1424` | `scripts/block.sh scaling lab-2026-12-10-a-c3 $LG scaling-2 $F` |
   | `pc-1423` | `scripts/block.sh scaling lab-2026-12-10-a-c2 $LG scaling-3 $F` |
   | `pc-1415` | `scripts/block.sh scaling lab-2026-12-10-a-base $LG scaling-4 $F` |

6. **Bring the three back** for the faults: `scripts/node.sh resume $M $F` on `pc-1415`, `pc-1423`
   and `pc-1424`. Each one returns once its worker serves the current snapshot.
7. **The faults.** On the sixth computer:

   ```bash
   scripts/block.sh fault lab-2026-12-10-a-f1 $LG fault-1 pc-1424 $F
   ```

   - It prints second 0, two minutes ahead, and, for each failed machine, the exact command to run
     there. Have the person at that machine ready: copy the line and run it **at once**, without
     waiting for the Integrador, well before second 60 (three minutes after the line appears). It waits for its seconds by itself, kills at second 60 and restores at second
     180, and waits until the machine is healthy. If it says `--at ... has already passed`, the
     kill was missed: let the block end, send it, and repeat it as `<run_id>-2`.
   - The block keeps 25 clients searching, sends the batch `fault-1` at second 59, one second
     before the kill, so that the failed machine still has tasks in flight, and reconciles at
     second 150 (machines down) and after the window. It lasts about 10 min.
   - If it ends with `WARNING: no task was in flight on the failed machines`, no task was taken
     over: run the same fault again as `<run_id>-2`
     (see [If something fails](#if-something-fails-1)).
   - Then [send](#sending-the-results-of-a-run) from all six.
   - Before the next fault, `scripts/node.sh status pc-1427 $F` on `pc-1427` must show four workers
     in the routing pool.

   Then F2 and F3 the same way:

   ```bash
   scripts/block.sh fault lab-2026-12-10-a-f2 $LG fault-2 pc-1424,pc-1416 $F
   ```

   ```bash
   scripts/block.sh fault lab-2026-12-10-a-f3 $LG fault-3 pc-1424,pc-1415,pc-1416 $F
   ```

   F3 is within Design A's limit: `pc-1423` alone keeps ingesting, indexing and searching.
   **What happened** (`lab-2026-12-10-a-f3`, noted on 2026-12-12): no second without service, and 4
   of the 11.4 million searches of the whole run failed, all of them among the 2.1 million sent while the
   machines were down and recovering. 2 failed in second 67, when both gateway tries went to killed
   machines still in the routing pool. The other 2 failed in second 180, when the restored workers
   entered the pool 0.2 s after starting, before loading the snapshot (36 `index not loaded yet`
   rejections). 9 index tasks were taken over by `pc-1423` 29–30 s after the kill, and the final
   check gave 29 of 29. A few failed searches around the kill and the restore are a result to
   explain, not a reason to repeat the block.

8. **The final check, right after `a-f3`**, during the minute of wait and before its sends. All
   200 update books are in by now, so the 29 expected answers are checked against the full index
   of 1,220 books. This happens after every fault of the design (statement §5.3), and it is the
   same logical state as at the end of Design B (§4.1). On the sixth computer:

   ```bash
   scripts/node.sh control $LG $F -- -check-queries /usr/share/boogle/expected/smoke+base+update.json
   ```

   It must end with `checked=29 mismatched=0 ... books=1220`. Its output goes with the sends of
   `a-f3`. If it is not 29 of 29, send `a-f3` as usual, copy the mismatched lines to the Inbox and
   tell the Integrador: it is a result to explain, and the session goes on.

### 3. Switch to Design B

On every machine: `scripts/node.sh down $M $F`, then remove the containers, volumes and networks
([section 4](#4-bring-the-cluster-up)). The bundle has `lab-b.hosts`, so nothing needs to be
fetched. In every terminal: `export F=deploy/cluster/lab-b.hosts`. In the rehearsal, from the
first `down` to Design B checked took about 11.5 min.

### 4. Design B

The same steps as Design A, with `b` in the run IDs and these differences:

1. **Start it.** `scripts/node.sh data $M $F` on **all five** cluster machines, at the same time if
   possible. Then on `pc-1427`, `scripts/node.sh init $M $F`, which ends with `balancer enabled:
   false`. Then `up` on `pc-1427`, the four workers and the sixth computer.
2. **Check it.** `scripts/node.sh status pc-1427 $F` on `pc-1427` shows three replica sets with a
   primary, the two shards with their zones, and the clocks. Write the largest `offset_ms` down.
3. **`lab-2026-12-10-b-load`.** The same two loads. There is no snapshot to wait for. Then the
   check, 29 of 29.
4. **The blocks, in the order of the queue** (#11–#17), each configuration with the same batch as
   in Design A. Every worker of Design B has a MongoDB member: `pause` keeps it running, so the
   data layer stays the same in every configuration.

   | # | Before it, on those machines | Then, on the sixth computer |
   |---|---|---|
   | 11 | — | `scripts/block.sh scaling lab-2026-12-10-b-c4 $LG scaling-1 $F` |
   | 12 | `node.sh pause` on `pc-1424`, then on `pc-1423` | `scripts/block.sh scaling lab-2026-12-10-b-c2 $LG scaling-3 $F` |
   | 13 | `node.sh resume` on `pc-1424` and `pc-1423` | `scripts/block.sh fault lab-2026-12-10-b-f1 $LG fault-1 pc-1424 $F` |
   | 14 | `node.sh pause` on `pc-1424` | `scripts/block.sh scaling lab-2026-12-10-b-c3 $LG scaling-2 $F` |
   | 15 | `node.sh pause` on `pc-1423`, then on `pc-1415` | `scripts/block.sh scaling lab-2026-12-10-b-base $LG scaling-4 $F` |
   | 16 | `node.sh resume` on `pc-1415`, `pc-1423`, `pc-1424` | `scripts/block.sh fault lab-2026-12-10-b-f2 $LG fault-2 pc-1424,pc-1416 $F` |
   | 17 | — | `scripts/block.sh fault lab-2026-12-10-b-f3 $LG fault-3 pc-1424,pc-1415,pc-1416 $F` |

   Because of this order, each B configuration finds a few more update books than its A pair (up
   to 55 of about 1,100): an unavoidable difference, listed in #28.
5. **About the faults of Design B:**
   - F2 sits at Design B's declared limit.
   - F3 is a **limit test**: `boogle-rs1` loses its majority, so the upper half of the index cannot
     be written and its indexing stops while it lasts. Searches keep reading that half from
     `pc-1427`'s secondary (`primaryPreferred`). That is the expected result, not an error of the
     session.
   - **What happened** (`lab-2026-12-11-b-f3`, corrected on 2026-12-12; this list used to expect
     the upper-shard searches to fail during the fault):
     - during the fault, search kept answering: 2 searches failed in second 67, when both gateway
       tries went to killed machines still in the routing pool;
     - the outage came with the restore: the routing pool emptied twice until `boogle-rs1` elected
       a primary, about 9 s after the restore, with 6 s without any answered search and 10,949
       refusals in one second;
     - 6 index tasks used their 5 attempts while `boogle-rs1` had no primary, and the
       reconciliation after the window reported 6 books `failed`. They are stored, not lost. Run
       `scripts/node.sh control $LG $F -- -retry-failed` before the final check, which then gives
       29 of 29 (without it, 18 of 29).
   - After F3, `node.sh status pc-1427 $F` must show `boogle-rs1` with a primary again.
   - Then **the final check**, as after `a-f3` ([2.8](#2-design-a)), with `$F` set to `lab-b.hosts`.
     It must give the same 29 of 29 with `books=1220`. Its output goes with the sends of `b-f3`.
6. **Optional, only on Friday if everything else is done** (#28): the limit test with `pc-1424`
   and `pc-1423` down, which leaves the config servers without a majority, as `b-f4`, with the
   batch `fault-3` again. All 200 update books are in by then, so its batch step is refused: the
   block still measures the searches and reconciles.

### Sending the results of a run

When a block ends, **wait one minute**: the sampler sends only closed minutes, and the last minute
of the block must be closed. Then send on **all six** machines. The sixth computer sends again
although `block.sh` already sent its files: that first send left out the minute that was still
open, and the second one adds its samples to the same folder:

```bash
scripts/collect.sh send <run_id> $M $F
```

Each machine sends its container logs gzipped and only since its last send of another run, so a
send no longer carries the runs before it. On `pc-1427` and the workers it still takes a minute
or two: the gateway and the workers log every search. On the laptop, once the six have sent:

```bash
scripts/collect.sh accept <run_id>
```

Do not start the next block before `accept` worked. If the upload fails, use the USB stick
([section 7](#7-take-the-results-off-the-lab)).

### Before leaving

`node.sh down` on every machine, after the last `accept`. Then `scripts/bundle.sh stop` on the
laptop.

### After the session

1. For each run, on the laptop:
   - write `results/<run_id>/clocks.txt`, one `<machine> <offset_ms>` line per machine: how many
     ms the machine's clock is ahead of the sixth computer's. From the `System time` lines of step
     1.4, count `fast` as positive and `slow` as negative, and subtract the sixth computer's value
     from the machine's;
   - then `go run ./cmd/runreport results/<run_id>`, which writes `timeline.csv`, `summary.md`
     and `resources.csv`;
   - then write `results/<run_id>/README.md`: what ran, the tag and commit, the faults with their
     times, and anything unusual.
2. The files over 25 MB do not go to git (`DECISIONS.md` #28, "Logs grandes"). For each run, the
   Integrador writes `large-files.txt` and a `.gitignore` that lists them, as in
   `results/lab-2026-12-09-a-f1-2/`. Then the Integrador uploads them as assets named
   `<run_id>.<machine>.<file>` to the GitHub Release `lab-2026-12-10`.
3. `git pull`, then commit the new `results/` folders and `docs/cluster/inventory.md` straight to
   `main` (`CLAUDE.md` §6). Add the files one by one or folder by folder, never `git add .`.
4. Anything that failed goes to the Inbox of `PLAN.md`: the date, who, which step and the exact
   error. Tell the Integrador which runs are missing, for Friday.

### If something fails

- **A block stops halfway:** do not reuse its run ID. Send what it left, note it in the Inbox, and
  run it again as `<run_id>-2`.
- **A fault block ends with `WARNING: no task was in flight on the failed machines`:** the failed
  machines had no unfinished task, so no takeover was seen (§4.2, §5.3). Send it as usual, then
  run the same fault again as `<run_id>-2`, once. If the rerun warns too, keep both and note it in
  the Inbox.
- **A fault machine does not come back** (`fault.sh restore` fails after 3 min): on that machine,
  `scripts/node.sh up $M $F`. Before the next block, `node.sh status pc-1427 $F` must show every
  member and four workers.
- **The sixth computer fails:** it runs no service of the cluster, so the cluster is fine. Fetch
  the bundle as `loadgen` on another lab computer, put its name and IP in the cluster files'
  `loadgen` line on the laptop, `bundle.sh hosts`, `fetch.sh` again everywhere, and restart from
  the current step.
- **`k6 update` ends with exit `103`** in `block.txt` and in the summary of a scaling block: that is
  expected. `block.sh` stops k6 through its API as soon as the batch is visible everywhere.
- **`block.sh` seems stuck after the fault window, or after the batch:** k6 is writing its reports.
  With many requests that takes minutes (up to 4 min in the rehearsal on one laptop). Wait; do
  not stop it.
- **The tag `lab-2026-12-10` is never moved or deleted**, and run IDs carry the real date.

## Reserve lab session (2026-12-11): what Thursday left

Friday 2026-12-11, from 12:30; the room is free until 21:30. It runs only the numbers of
Thursday's queue that were not done, or must be repeated, as the Integrador wrote them in the
Inbox of `PLAN.md` (L7). Same tag and bundle, `lab-2026-12-10`; run IDs carry the real date:
`lab-2026-12-11-<design>-<step>`. The cluster starts empty again, so each design that has runs
left is set up and loaded once.

1. **Set up** as on Thursday ([1](#1-set-up-once-for-both-designs)): the laptop's IP, serve, clean,
   fetch, the three names and the clocks.
2. **Design A, only if one of its runs is left.** Start it and load it as on Thursday
   ([2.1–2.3](#2-design-a)), as `lab-2026-12-11-a-load`. Then the runs left, in the queue order,
   each with the pauses its configuration needs:

   | Configuration | Workers paused before it |
   |---|---|
   | C4, F1, F2, F3 | none |
   | C3 | `pc-1424` |
   | C2 | `pc-1424`, `pc-1423` |
   | Base | `pc-1424`, `pc-1423`, `pc-1415` |

3. **Design B.** Start it ([4.1–4.2](#4-design-b)). Then `lab-2026-12-11-b-load`: the smoke and
   base loads, the check (29 of 29), and **the update batches Design B already ran on Thursday, in
   the same order**, so the index holds the same books as it would have on Thursday. One command
   per batch, on the sixth computer, for example after a Thursday that reached #13:

   ```bash
   scripts/node.sh control $LG $F -- -batch scaling-1
   ```

   ```bash
   scripts/node.sh control $LG $F -- -batch scaling-3
   ```

   ```bash
   scripts/node.sh control $LG $F -- -batch fault-1
   ```

   Each ends with a `batch finished` line with `visible_on_all` equal to its books. Then send
   `lab-2026-12-11-b-load` from all six.
4. **The runs left**, in the queue order, with the pauses of the table in step 2 and the commands
   of [4.4](#4-design-b) with the new run IDs. At the 2026-12-09 pace these are `b-c3`, `b-base`,
   `b-f2` and `b-f3`: about 40 min to set up and load, then 4 blocks of 16 min. After the design's
   last block (`f3`, unless only scaling runs were left), **the final check** of
   [2.8](#2-design-a), as Thursday would have run it.
5. **Sending, before leaving and after the session**: as on Thursday. The runs of the day go in
   the same Inbox note: which Thursday number each one replaces.
