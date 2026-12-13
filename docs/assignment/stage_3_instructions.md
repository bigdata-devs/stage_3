## Stage 3

## Building and Evaluating a Distributed Search Cluster

Search Engine Project

Big Data

Grado en Ciencia e Ingeniería de Datos Universidad de Las Palmas de Gran Canaria

## 1 Introduction

Stage 1 compared programming languages and the structures used to store and index documents. Stage 2 turned those operations into services and coordinated them on one machine. In Stage 3,

those services run on a cluster, and each service is replicated across machines.

The project continues to use the search engine built in the previous stages. Each group will

deploy at least two distributed designs, measure them under comparable conditions, and use the results to decide which one to adopt for the tested workload.

## Required Work

- Run at least two instances of each of the Crawling, Indexing, and Search services on different cluster nodes in each design.

- Show that any application worker can take on any of the three tasks. Identify which node actually performs each task.

- Discover web-service instances automatically and direct search traffic to instances that are ready to serve it.

- Compare the deployed designs under load and inject controlled node failures in each one. Check service availability and data integrity separately.

- Recommend a design and explain which results support the choice, where it has limits, and what might change the decision.

The design examples in Section 3 are starting points. Groups may use, adapt, or replace them. Evaluation is based on demonstrated behavior and the quality of the comparison. [URL 🔗](#page-0)


## 2 System Architecture Overview

## 2.1 Replicated Services

A service replica is a running instance of an application service. A data replica is a copy of a document, an index, or an index partition. The deployment must account for both: two copies of an index do not provide a second process that can answer queries.

- Crawling: Multiple crawler instances retrieve documents in parallel. Explain how they claim work, avoid duplicate downloads, and make completed documents accessible to indexers on other nodes.

- Indexing: Multiple indexer instances process documents concurrently. Specify which updates they own, how retries are handled, and when an index update is ready for search.

- Searching: Multiple search instances serve requests. A gateway or load balancer selects ready backends. Searches must return the expected results for the published index state, including when relevant data is stored on another node.

Each service must have at least two running instances on distinct physical computers in each compared design. Different services may share a computer. Report the actual hosts, worker identities, process replicas, and internal thread counts separately. Multiple containers on one computer do not demonstrate deployment across machines.

## 2.2 Interchangeable Workers

Every application worker must be able to ingest, index, and search. Workers can have different current assignments and do not need to run every task at the same time. A worker must be able to take on a different role using the deployed software and its assignment or configuration mechanism, without source changes.

Provide a node-by-task matrix with evidence of an executed ingestion, indexing, and search operation for each worker. Link each entry to a task or request identifier and the node that performed it. Identify supporting infrastructure, such as a gateway or coordination service, separately from application workers.

## 2.3 Coordination and State

Explain how workers find work, claim it, report completion, and resume it after failure. An indexer may receive work only once the corresponding document is ready. Show how a newly assigned worker accesses the document and index state it needs without manually copying files for the demonstration.

For each design, document document placement and durability, index placement and replication, and the rule that determines when a search can see an update. Identify components on which the cluster still depends, even if all application services are replicated.


## 3 Architecture Options and Request Routing

Choose at least two designs that differ in a meaningful architectural decision, such as index placement, update propagation, or the location of query computation. Changing only the replica count is a scaling experiment within one design.

## 3.1 Example A: Complete Local Index Copies

Each search instance reads its own complete inverted index. Indexers build or update the index and a publication mechanism distributes versioned copies to the search instances. A load balancer routes queries to available instances. Compare the cost of storing full copies and publishing updates with the latency of querying a local index.

## 3.2 Example B: A Distributed In-Memory Index

Search and indexing instances use a shared logical index whose partitions and backups reside in the RAM of different cluster members. A platform such as Hazelcast is one implementation option. Document which member stores each partition or backup and how an index lookup reaches the required data. Measure the effects of remote access, replication, and rebalancing. [URL 🔗](https://docs.hazelcast.com/hazelcast/5.7/data-structures/multimap)

Groups may also distribute application computation. For example, the Hazelcast distributed executor can send work to cluster members. If you use distributed computation, show what task ran, where it ran, and what result it returned. Accessing a distributed index alone is not evidence that application tasks execute on multiple members. [URL 🔗](https://docs.hazelcast.com/hazelcast/5.7/computing/executor-service)

## 3.3 Discovery, Readiness, and the Search API

Each design must discover new or replaced web-service instances automatically and route search requests according to their readiness. A check must reflect the instance’s ability to serve the required index state. Document the public API route, the internal service endpoint, and any path translation the gateway performs. Keep internal operations and health endpoints outside the public search API unless deliberately exposed and documented.

Consul with Nginx is one option. Service instances register as they start, Consul runs readiness checks, and an integration such as Consul Template updates the Nginx upstream. Other designs may use different discovery, checking, or routing mechanisms. [URL 🔗](https://developer.hashicorp.com/consul/docs/discover/load-balancer/nginx)

In each deployment, trace one new instance joining, one unavailable instance leaving the routing pool, and a recovered instance serving traffic again. Record health states, effective routing membership, and backend request identifiers. Check how long changes take to propagate.


## 4 Comparative Benchmark

## 4.1 Design the Comparison

Before running the benchmark, state the workload and the question you want to answer. For example: how does using a shared index affect query latency, memory use, and the time between an index update and its visibility to search?

Use the same corpus, tokenizer, query set, expected results, resource budgets, and load settings in paired runs. Keep routing and cache policy comparable unless they are part of the design change. List unavoidable differences and explain how they affect the conclusions. Check query equivalence against the same logical index state before comparing speed.

Use a matched baseline and at least three comparable scaling configurations for the study. Report physical computers and service instances separately; if only processes are added in a configuration, report the result as process scaling. Record the hardware, network, runtimes, data placement, and backup settings. Specify the warm-up, measurement window, workload concurrency, and repetitions, and retain raw results with run identifiers.

## 4.2 Measurements

| Measure | What to Record |
| --- | --- |
| Ingestion | Successfully stored documents per second, with an explicit |
|   | completion point. |
| Indexing | Completed documents, tokens, or postings per second; use the same |
|   | unit in paired runs. |
| Search | Successful queries per second, mean and p95 latency, maximum |
|   | latency, and errors or timeouts. |
| Index freshness | Elapsed time from a completed update to correct search results from |
|   | the eligible backends. |
| Resource use | CPU, memory, and relevant network use per node. Include the cost |
|   | of data replicas and supporting processes. |
| Recovery | Observed outage and recovery time, task takeover, and data |
|   | integrity under the paired fault scenarios. |

## 4.3 Make a Decision

Show results side by side, with run IDs and units. Explain which design you would choose for the tested workload and why. A design can use less memory yet have slower tail latency, or recover faster while making updates visible later. Identify the trade-offs that matter to your decision. If a result is inconclusive, report that and specify what experiment would resolve it.


## 5 Chaos Engineering and Fault-Tolerance Testing

In each design, induce real failures in the lab deployment while the workload is running. Begin with a healthy baseline, state the expected behavior and supported failure limit, and prepare a restoration procedure. A controlled process stop or node disconnection can be used; record which type of failure you actually induced.

## 5.1 Node-Loss Scenarios

- 1. One node: Required in each design. Stop or disconnect a node while queries and ingestion/indexing work are active. Observe which instances and tasks are affected.

- 2. Two or three nodes: Test concurrent loss where the topology leaves enough surviving nodes for a meaningful experiment. Keep the affected nodes unavailable together during the measurement window. Justify scenarios that cannot be run.

- 3. Restore and repeat: Restore a comparable baseline between independent runs. Record the affected hosts, roles, fault timing, and duration so that the tests can be compared.

Label experiments beyond the declared tolerance as limit tests. Record any outage, incomplete results, or data loss. A failure observed in a well-designed experiment is a result to explain; it does not establish resilience.

## 5.2 Availability and Recovery

Continue to send requests before, during, and after the fault. Record successful and failed

requests, timeouts, retries, stale or incomplete responses, latency, and any period with no service. Correlate these measurements with readiness changes, traffic redistribution, and the worker that

takes over a task. Show when a recovered node can receive work again.

Report how long the service was unavailable, if at all, and when it returned to the declared recovery condition. A service that recovers after an outage did not remain continuously available.

## 5.3 Data Integrity

Track document identifiers, expected contents or checksums, and index versions. Reconcile documents and updates acknowledged before and during the fault with the data found on surviving nodes and after recovery. Check expected query results and identify missing, duplicated, or stale work. Distinguish temporary inaccessibility from permanent data loss, and record how unacknowledged tasks were retried or resumed.

For each design, state separately how many concurrent node losses were tested, which runs had no observed interruption, and which runs had no observed data loss. Link these claims to the corresponding logs or measurements.


## 6 Deliverables

Submit one PDF report through the virtual campus. Only one member of the group should upload it. The report must link to the group’s repository and the demonstration video, and refer to the specific files and runs supporting its conclusions.

## 6.1 Written Report

- 1. Cover page: Course, academic year, project title, group name, student names and IDs, and repository URL.

- 2. Objectives and alternatives: What changed from Stage 2, what designs were deployed, and what decision the comparison addresses.

- 3. Deployment and coordination: Diagrams of both designs, physical hosts and service replicas, the node-by-task matrix, data and index placement, task ownership, and discovery and routing behavior.

- 4. Experimental method: Workload, configurations, controls, measurement windows, failure scenarios, and steps to reproduce the experiments.

- 5. Results: Comparable benchmark tables or plots, run IDs, evidence of readiness and rerouting, fault timelines, and checks of data integrity. Refer to relevant video timestamps.

- 6. Design choice: The recommended design, evidence and trade-offs behind the choice, limitations, and remaining work.

## 6.2 Repository

Use the project repository naming convention:

    https://github.com/<group_name>/stage_3

Include the service source code, separate deployment configurations for the compared designs, and the actual scripts or commands used to reproduce the workloads and fault tests. Provide the dataset or reproducible acquisition instructions, expected query results, raw logs and measurements, and a mapping from run IDs to reported figures.

The README.md must identify the prerequisites and versions, explain how to deploy each design on the lab machines, and include the link to the demonstration video. Include the configuration of the tools you chose.


## 7 Demonstration and Evaluation

## 7.1 Demonstration Video

Record a laboratory demonstration using the assigned hardware. Aim for 4–7 minutes, with a maximum of 10 minutes. Upload it as an unlisted YouTube video and link it from the report and repository README. Use the title [Stage 3] Search Engine Project – Group Name (ULPGC).

Show the two deployments and the service instances on different hosts, a representative workload, and evidence of discovery and healthy routing. Include a controlled node failure, the observed behavior of the surviving instances, and the recovery or data checks. Narration or captions should identify the run and the evidence shown. The full set of measurements belongs in the report and repository.

## 7.2 Evaluation Criteria

| Area | Weight Assessment Focus |
| --- | --- |
| Architecture, fault tolerance, and | 20% Working replicated services, interchangeable |
| video demonstration | workers, routing, coordination, state protection, |
|   | and an observable laboratory demonstration. |
| Implementation and code quality | 20% Modularity, readable code, and reproducible |
|   | configuration and deployment. |
| Written report | 20% Clarity, completeness, traceable evidence, and |
|   | accurate diagrams and explanations. |
| Scalability, performance, and | 20% Comparable benchmarks, controlled fault tests, |
| fault tolerance | integrity checks, and a choice supported by |
|   | measurements. |
| Individual oral defense | 20% Understanding of the submitted work, individual |
|   | contribution, and interpretation of the results |
|   | and design trade-offs. |

The architecture criterion assesses how the submitted system works; the experimental criterion assesses how the comparison was conducted and what the observations support. No particular product or example architecture earns credit by itself.

## 7.3 Individual Oral Defense

The oral defense is mandatory for every student and is assessed individually. It accounts for 20% of the Stage 3 grade.

Each student has up to four minutes to present their contribution and explain a design decision or result. Be prepared to answer questions about the implementation and the evidence behind the group’s choice. Students who do not take part receive no credit for the defense component. The schedule will be announced in advance.
