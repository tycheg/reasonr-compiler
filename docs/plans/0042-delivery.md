# Plan: delivery — environments, the pipeline, dependencies, backups

| | |
|---|---|
| **Basis** | The author's request of 2026-12-12: automate deploying an environment and the whole delivery of a product on ReasonR (the build, the tests in different configurations, updating the software itself), how the dependencies are deployed and updated (PostgreSQL, MongoDB, S3, ClickHouse and the rest), and the backup strategy. The scope below is a proposal: the decisions of §9 are the author's |
| **Status** | Draft 2026-12-12 |
| **Repositories** | `reasonr-compiler` (the template, `reasonr new`), `reasonr-engine` (the engine's operations), a new `reasonr-deploy` (the chart, the workflows), the adapters, `reasonr-docs` |

---

## 1. What there is, and what is missing

A product on ReasonR is four parts: the model, the integrations, the interface and the platform (`reasonr new` makes them, each with its CI). The pieces of delivery exist one by one:

| There is | Where |
|---|---|
| The platform's image: the engine from its manifest, the interface's build, the configurations | `reasonr-build`, the platform's `src/Dockerfile` |
| The configuration checked against the model before a start | `reasonrd check --config` |
| The schema migrated from the model's difference, at start or by `reasonrd migrate`; manual migrations in the language | RFC §32 |
| Incompatible changes stopped in CI: the schema against the released one, the API contract | `reasonr check --against`, `reasonr api` |
| The tests on `memory`, `api`, `web`, `mcp`, on any configuration (`--config`) | `reasonrd test` |
| The sign-in's realm made from the model; Keycloak's manifests | `reasonr-auth realm`, the pilot's `deploy/keycloak` |
| Metrics and structured logs | `telemetry` in `engine.yaml` |
| The forget journal and its replay | `crypto.forget_log`, `reasonrd sensitive replay` |

RFC §32 also specifies an export and an import of a canonical format (NDJSON of the snapshots, the timers, the schema's version, the wrapped keys, the events if kept), but the engine has no command for them yet.

What is missing is the line from a commit to production and back: environments declared rather than built by hand, the tests over the configurations production uses, a promotion of one artifact, the dependencies' life cycle, updating the framework itself, and backups that are restored on a schedule. The pilot was deployed once by hand (Keycloak on kind, 2026-12-09); nothing of it repeats.

## 2. Principles

1. **Declared, in git.** An environment is files in the platform's repository; a controller makes the cluster match them. Nobody changes production by hand, and every change has a commit and a review.
2. **One artifact, promoted.** A release is built once and the same digest goes through staging to production; an environment differs only by its configuration and its secrets.
3. **The model's checks are the gates.** What the compiler and the tests can stop never reaches an environment: the schema's compatibility, the API contract, the sensitive data, the configuration against the model.
4. **The parts release apart, compatibly.** The model changes daily, the platform monthly, the framework with its releases. Each pins the others' versions, and a bot moves the pins.
5. **A backup is what was restored.** Every backup has a scheduled restore that runs the tests on the restored data.

## 3. The artifact and the environments

**The release artifact** is an image `<name>-app:<version>`: the platform's image plus the model's program (`reasonr build -o`, with the program's hash) as one layer. Its digest is what an environment names. Until the engine starts from a built program (roadmap item 31.1), the layer carries the model's sources and the engine compiles them at start.

**The environments**, in the platform's repository:

```text
deploy/
  chart-values.yaml           what every environment shares
  environments/
    preview/                  per pull request (the software factory's F3): a namespace, a demo tenant, an ephemeral realm
    staging/                  the release candidate on a copy of production's shape
    production/
      environment.yaml        the artifact's digest, the replicas of each role, the dependencies, the domains, the tenants
      engine.yaml             the engine's configuration (checked by reasonrd check in CI)
      secrets.yaml            references to the secrets' store, never values
```

`environment.yaml` names each dependency as **managed** (a cloud service: a DSN from the secrets) or **operated** (an operator in the cluster, with its version and size), so one description serves a cloud and a customer's own data center.

**Where it runs.** Kubernetes, through a chart the framework publishes (`reasonr-deploy`):
- the engine's roles as Deployments: `api` scaled by load, `timers,dispatch` as a few instances (stateless kind); a process per bounded context where `contexts:` says so;
- the migration as a Job before the rollout;
- probes, the metrics' scrape, the dashboards and alerts of the engine's metrics;
- the integration service and Keycloak beside it.

A product on one host (a small customer) gets the same description rendered as Docker Compose.

## 4. The pipeline

| When | What runs | Gate |
|---|---|---|
| **A pull request**, in the part it changes | the model: `fmt --check`, `check` (schema against the released one, the API contract, the sensitive data), the affected tests (`--affected`) on `memory` and `api`; the integrations: their tests, one on `reasonrd dev` with the model; the interface: the interfaces against the model, the typecheck, the tests; the platform: the image, `reasonrd check --config` of every environment against the model | all green; a preview environment with its URL |
| **main** of any part | the full matrix below; the image signed, with its SBOM | green; the artifact pushed by digest |
| **A release** | the artifact promoted to staging by a pull request to `deploy/`; the smoke tests and the load baseline (`*.perf.rr` against the last release) on staging; a manual run of the acceptance tests (the manual driver) when the release says so | a person approves the promotion to production |
| **Production** | the controller applies; the migration Job; the rollout by role; the health checks; an automatic rollback when the health fails | — |

**The test matrix** is declared once, in the platform, and runs on main and on every release:

| Axis | Values |
|---|---|
| Driver | `memory`, `api`, `web`, `mcp` |
| Configuration | the engine kinds the product uses × the stores it uses (PostgreSQL, MongoDB), each at every version production may run (§5) |
| Model | the base and each tenant's extension |
| Coverage | `--coverage ui,transitions,model`, the uncovered listed |

A configuration's dependencies start as service containers for the run, so a developer runs the same matrix locally (`make matrix`). Large models shard the tests over the test workers (plan 0018).

**The compatibility of two versions at once.** During a rollout the old and the new engines run together on the migrated schema. Two checks guard it on every release:
1. the previous release's tests pass on a database migrated to the new release's schema (expand before contract: a removed field is removed one release after nothing reads it);
2. a mixed rollout test: old and new instances serve one tenant while the tests run.

## 5. Dependencies

| Dependency | Holds | Managed | Operated (recommended operator) | Updating |
|---|---|---|---|---|
| **PostgreSQL** | the state, projections, the event store, the outbox, the flags; Keycloak's database | RDS, Cloud SQL, Azure | CloudNativePG | minor: a rolling restart by the operator; major: a new cluster fed by logical replication, a switch, the old cluster kept for the rollback |
| **MongoDB** | the same, for products on MongoDB | Atlas | Percona Operator for MongoDB | a rolling update of the replica set; `featureCompatibilityVersion` raised one release later |
| **S3** | uploaded files (after the files adapter of this plan), the backups | S3, GCS, Azure Blob | Ceph RGW or Garage on premises (MinIO's community edition is in maintenance mode: check before choosing it) | managed; versioning and replication to another account |
| **ClickHouse** | analytics, the wide event table (roadmap item 19): not authoritative, rebuilt from the event store | ClickHouse Cloud | the Altinity operator | rolling over replicas; a rebuild from events if a migration breaks |
| **Kafka** | the bus, a context's reactions across processes | MSK, Confluent | Strimzi | rolling; the topics' schema from the model's events |
| **Keycloak** | people, the systems' service accounts, agents | — | the Keycloak operator | the realm from the model (`reasonr-auth realm`) applied by a Job; Keycloak's own updates rolling |
| **Vault** | the KMS master key | cloud KMS | the Vault operator | rolling; the key never leaves it |

**A support matrix per release.** Each ReasonR release names the versions of each dependency it is tested with; the adapters' conformance tests run on each of them in the framework's CI, and the product's matrix (§4) runs on the versions its environments use. A dependency's update is a pull request to `environment.yaml`: the matrix runs with the new version first, then staging takes it, then production.

**What this plan adds to the engine:**
- a files adapter on S3 (today `files` is a directory), with signed links as now;
- readiness that says what is missing (the store, the KMS, the bus) for the chart's probes;
- `reasonrd migrate --plan`: what a migration will do and how long it may take, for the release's review;
- `reasonrd export` and `reasonrd import` of RFC §32's canonical format, the whole store or one tenant: the logical backups of §7 and the change of an engine kind of §6 need them.
- `reasonrd verify`: a consistency check of a store, each synchronous projection and uniqueness index against the entities, for the drill of §7.

## 6. Updating the software

| What | How |
|---|---|
| **The model** | daily, through the pipeline; a risky change behind a feature flag, rolled out by tenant (`reasonrd feature`) |
| **The integrations, the interface** | their own images and builds, pinned by the platform; the interface's build is in the platform's image |
| **The platform** | its image rebuilt on a change of the manifest or the configuration; the same promotion |
| **The framework** (the compiler, the engine, the adapters, the web packages) | a bot opens one pull request per part moving every pin of a ReasonR release together (`reasonr`, `reasonrd`, `reasonr-build`, the manifest, the npm packages, `reasonr.yaml`'s modules); the matrix decides; the release notes name what each pin changes, and `reasonr fmt --migrate` rewrites the syntax a release replaces |
| **The engine's own tables** (`rt_*`) | migrated by the engine at start, compatible with the previous release during a rollout (§4) |
| **An engine kind's change** (stateless to another) | not a rolling update: an export and an import into a new environment, a switch of the traffic, the old one kept for the rollback |

## 7. Backups

**What is backed up, and what is not:**

| Data | Backed up | Why |
|---|---|---|
| The main store: entities, timers, the outbox, uniqueness, the wrapped keys of sensitive data | continuously | the system of record |
| The event store, the audit store | continuously | history; the debugging tools (roadmap item 28) read it |
| The forget journal | continuously, kept longest | replayed after every restore |
| Uploaded files | S3 versioning and replication | — |
| The KMS master key | Vault's snapshots, and the unseal keys apart, offline | without it every sensitive value is lost |
| Keycloak's database | continuously | people's accounts |
| The platform's repository | git | the environments are rebuilt from it |
| Asynchronous projections, ClickHouse | no | recomputed: a fill migration, a rebuild from events |

**How:**
- **PostgreSQL:** WAL archiving and base backups to S3 (Barman Cloud through CloudNativePG, or pgBackRest), point-in-time recovery; RPO about a minute.
- **MongoDB:** Percona Backup for MongoDB, oplog for point-in-time recovery.
- **S3:** versioning, replication to another account, and object lock on the backups' bucket, so a stolen credential cannot delete them.
- **Logical backups:** a daily `reasonrd export` per tenant (the canonical NDJSON). They restore one tenant without touching the others, survive a change of store or engine kind, and are what a customer leaving takes with them.

**Restoring keeps three rules:**
1. **Every store to one point in time.** The effect stream between the stores is delivered at least once and idempotently by position, so the event store and the projections converge on the main store's point; a store restored to a later point than the main one is an error the restore tool refuses.
2. **The forget journal is replayed.** A restore brings back the keys of subjects forgotten since the backup; `reasonrd sensitive replay` from the journal, restored to its latest point and not to the backup's, forgets them again before any traffic comes in. A restore that skips it is not finished.
3. **Old backups age out.** The retention is bounded (30 days of point-in-time, 12 monthly logical backups, by default), so a forgotten subject does not live on in a backup beyond what the product promises.

**Targets** (defaults, per environment in `environment.yaml`): RPO 5 minutes, RTO 1 hour for production; a tenant's restore from its logical backup in 4 hours.

**The drill.** Every month, and after a change of the backup's configuration, a Job restores production's backups into a scratch environment, replays the forget journal, runs the smoke and acceptance tests and `reasonrd verify` on the restored data, measures the RTO, and deletes the environment. A failed drill is an incident.

## 8. Risks

- **The chart becomes a second engine configuration.** It only places the engine; `engine.yaml` stays the one source of the engine's settings, checked against the model.
- **The matrix grows too slow.** Its axes are the product's own: the stores and the kinds its environments use, not every one; the affected tests on pull requests; workers for the rest.
- **Operators on premises are a skill a customer lacks.** The managed path stays first; the operated path comes with the runbooks the drills exercise.
- **A restore that brings back forgotten people.** Rule 2 of §7, and the drill checks it with a subject forgotten after the backup.

## 9. Decisions to make

| # | Question | Recommendation | Alternative |
|---|---|---|---|
| D1 | Where products run | **Kubernetes through a published chart**; Docker Compose for one host | Our own operator; Nomad |
| D2 | How environments are applied | **GitOps with Argo CD** from the platform's `deploy/` | Flux; pushes from CI |
| D3 | Dependencies | **Managed where the cloud has them, operators on premises**, both in one description | Always operators; always managed |
| D4 | The release artifact | **An app image: the platform's image plus the model's program**, promoted by digest | The platform's image with the model mounted at deploy |
| D5 | The rollout | **Rolling, migrations first, expand before contract**; blue-green only for a kind's change or a store's major version | Blue-green always |
| D6 | Files | **An S3 files adapter in this plan** | Files on a shared volume |
| D7 | The pipeline's code | **Reusable workflows published by the framework** (`reasonr-deploy`), which the template's CI calls | A copy in every project |
| D8 | The backup targets | **RPO 5 min, RTO 1 h, a monthly drill** | Per product only |

## 10. Stages

| Stage | Result | Done when |
|---|---|---|
| **P0. By hand, written down** | The pilot deployed to a real cluster with PostgreSQL, Keycloak and Vault, step by step in a runbook | The pilot runs in a staging environment from the runbook alone |
| **P1. The chart** | `reasonr-deploy`: the roles, the migration Job, the probes, the metrics, the Compose rendering; the template's platform gets `deploy/` | `reasonr new` then `make deploy` brings up staging on kind |
| **P2. The pipeline** | The reusable workflows: the pull request's checks with a preview environment, main's matrix, the signed artifact, the promotion by a pull request | A model change reaches staging with no step by hand |
| **P3. Dependencies** | `environment.yaml` with managed and operated dependencies; the support matrix in the framework's CI; the update runbooks as Jobs | PostgreSQL's major update done on staging by the runbook |
| **P4. Updating the framework** | The pin bot; the two compatibility checks of §4 | A ReasonR release reaches the pilot's production through the bot's pull requests |
| **P5. Backups** | `reasonrd export` and `import`; the backups of §7 configured by the chart; the restore tool keeping its three rules; the monthly drill | The first drill restores the pilot's staging within the RTO, with a forgotten subject staying forgotten |
| **P6. S3 files and analytics** | The S3 files adapter; ClickHouse joins with roadmap item 19 | The pilot's files on S3; the drill covers them |

P0 needs nothing new; P1–P2 come before the software factory's preview environments (plan 0038, F3), which reuse them.
