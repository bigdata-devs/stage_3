# Runbook

Exact commands to deploy Boogle Engine on several machines. Every command runs from the root of
the repository, in Git Bash on the Windows laptops and in bash on the Linux lab machines. The
design behind them is `DECISIONS.md` #20; how the pieces coordinate and fail is in
[docs/coordination.md](docs/coordination.md).

Benchmark and chaos commands are added here in Phase 4.

## 1. The machines

| Kind | How many | Runs | Stopped in chaos tests? |
|---|---|---|---|
| `infra` | exactly 1 | MongoDB, Garage, the Consul server, the search gateway | no: outside the fault plan |
| `worker` | the rest (≥ 2, 4 in the lab) | a Consul client agent and one `cmd/worker` with the roles of its line | yes |
| load generator | 1 laptop, not in the cluster file | the book mirror (`cmd/corpus serve`), the image bundle, k6 | no |

The **cluster file** (`deploy/cluster/*.hosts`) has one line per machine:

```
MIRROR_URL=http://192.168.1.50:8080
# name    lan_ip          kind    roles
infra     192.168.1.10    infra   -
lab-2     192.168.1.11    worker  ingestion,indexing,search
```

- The `lan_ip` is the address the other machines reach this one at. It is written in the file, never
  guessed (`DECISIONS.md` #6): on Linux `ip -4 addr`, on Windows `ipconfig`.
- To change what a worker does, edit its `roles` and run `scripts/node.sh up` on it again: no code
  changes (assignment §2.2). The `lab.hosts` used in each lab session is committed with that
  session's `lab-YYYY-MM-DD` tag, as the record of which machine ran which roles.
- `MIRROR_URL` points the ingestion role at the book mirror on the load-generator laptop
  (`DECISIONS.md` #8). Without it, ingestion downloads from `gutenberg.pglaf.org`.

Start from `deploy/cluster/example.hosts`:

```bash
cp deploy/cluster/example.hosts deploy/cluster/lab.hosts
```

## 2. Ports and the Windows firewall

| Machine | Port | Used by |
|---|---|---|
| infra | 8300/tcp | Consul RPC, client agents to the server |
| infra and workers | 8301/tcp and 8301/udp | Consul gossip between all agents |
| infra | 27017/tcp | MongoDB, from the workers |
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

The images must already be on every machine: built from the repository on a laptop
(`docker compose build`), or loaded from the image bundle in the lab (`DECISIONS.md` #11).

The infra machine starts first:

```bash
scripts/node.sh up infra deploy/cluster/lab.hosts
```

Then every worker, each one with its own name:

```bash
scripts/node.sh up lab-2 deploy/cluster/lab.hosts
```

`up` returns once every container of the machine is healthy. On a worker, that includes its Consul
agent having joined the server. If the server cannot be reached, `up` fails after about 2 minutes.

## 5. Check it

```bash
scripts/node.sh status infra deploy/cluster/lab.hosts
```

- **Consul members:** every machine of the file must be `alive`. This also proves that the gossip's
  UDP gets through.
- **Search routing pool:** one `server <ip>:7000` line for every worker with the search role.
- `scripts/net_check.sh deploy/cluster/lab.hosts` now says `open` for every port.

## 6. Ingest and search

From the infra machine, submit books and wait for them:

```bash
scripts/node.sh control infra deploy/cluster/lab.hosts -- -ids 11,84
```

Search through the gateway from any machine. `X-Served-By` names the worker that answered:

```bash
curl -s -D - "http://<infra-ip>:7003/search?q=alice"
```

Other flags of `control` (`-from/-to`, `-discover`, `-retry-failed`) are in
[docs/control.md](docs/control.md).

## 7. Stop

On each machine (workers first, infra last):

```bash
scripts/node.sh down lab-2 deploy/cluster/lab.hosts
```

`down` keeps the volumes (datamart, books, Consul state). On the lab machines everything is lost at
the next reboot anyway (`DECISIONS.md` #9).

## Rehearsing on one computer

`deploy/cluster/single-host.example.hosts` puts the infra machine and two workers on one computer.
The workers use other ports (`port=`, `serf=`), so the three can coexist. This tests the scripts
and the LAN addressing before a session with several laptops. **It never counts as distinct
physical hosts.**

```bash
cp deploy/cluster/single-host.example.hosts deploy/cluster/single-host.hosts
```

Then edit `deploy/cluster/single-host.hosts` to put your LAN IP on every line, and run
`scripts/node.sh up infra`, `up w1` and `up w2` with that file. Stop the local `docker compose`
stack first: it uses the same host ports.
