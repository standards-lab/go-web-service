# Changelog

All notable changes to `github.com/standards-lab/go-web-service` are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the service adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). The service is unreleased; changes
accumulate under [Unreleased] until the first cut.

## [Unreleased]

### Added

- Messaging: go-messaging's runtime over its NATS JetStream broker and its Postgres outbox and
  inbox. The `messaging` block (`APP_MESSAGING_*`: `source`, `relay_poll`, `relay_timeout`) and
  the `nats` block (`APP_NATS_*`: `url`, `name`, `stream`, `prefix`, `owner`, `duplicates`,
  `max_age`) configure it; `config.json` sets the source `web-service`, the owned stream
  `WEB_SERVICE` under the prefix `web-service`, and a local NATS URL, and an invalid block fails
  startup naming it. The service owns the stream and creates or updates it at start, and an
  event's NATS subject is its type. The messaging migration set (`messaging`) runs first,
  beneath blobfs's and the service's own, its statements verified at startup with the other
  stores', and the database admin's listings and state reset cover it. The broker starts in the
  pool's layer and the relay, the reactor that publishes the outbox's committed events, after
  the schema; `/readyz` lists the `broker` and `relay` checks. With NATS down the service is
  unready and keeps running, ready again when NATS returns. The relay holds the quiesce gate
  for each row, so a schema verb runs with it paused, and it drains after the server,
  publishing in a last pass what was committed during the drain.
- The service's events, one per public command that changes state, each committed through the
  messaging runtime's recorder in the transaction that makes the change true, its subject the
  id of the entity its type names and its data that entity's stored state under the API's field
  names, never a file's content. The organization domain emits
  `web-service.organization.created`, `.edited`, `.transferred`, and `.deleted`, and
  `web-service.organization.logo.uploaded` and `.logo.deleted`; a logo `PUT` that replaces a
  logo emits no `logo.deleted`. The document domain emits
  `web-service.document.directory.created`, `.moved`, and `.deleted` (an empty directory's
  delete and a branch's mark both, for the marked directory alone), and
  `web-service.document.file.uploaded`, `.moved`, and `.deleted`; a file move's `size` and
  `etag` are null for a pending file. A command that fails commits no event, and neither does a
  retry of a delete already under way (a repeated file delete or branch mark), a read, the
  sweep's reclamation, or a purge. The organization's document root emits `directory.created` in the
  transaction of the first write that creates it, a seed's among them. Every seed write that
  creates an entity emits its command's event, and a rerun over a seeded schema emits nothing.
  A state reset emits one `web-service.database.reset`, its data the state's name, after its apply
  and before its seed, through `database.OnReset` on go-database's reset hook; its revert drops
  the outbox, so it loses the events still unpublished. The schema verbs emit nothing. Every
  type and its data are public API, cataloged in the README's Messaging section.
- The event convention and catalog, in the README's Messaging section: the one-event rule, seeds
  and the reset emitting, the type naming rule, and each type's emitting commands, subject, and
  data. The section is the guide to adding an event: where its kind
  and data are defined, how a command emits it, how the unit and integration tiers test it
  (the outbox recorder, `integration.Subscribe` and `Stream.Await`, and a marker for absence),
  and how to watch it with slab.
- `slab events watch`, which prints each event the service publishes as it arrives, until
  interrupted (exit 0): its type, id, subject, time, and data, in slab's output style. It binds
  the `WEB_SERVICE` stream through go-messaging's NATS broker as a non-owner and reads it with
  JetStream's ordered consumer filtered on `web-service.>`, ephemeral and unacknowledged, which
  it deletes on exit. It shows only new events unless `--from-start` replays the stream first.
  With nothing answering it exits 1 naming `mise run db:up`, and with no stream `mise run serve`.
  The root flags `--nats`, `--nats-stream`, and `--nats-prefix` (`SLAB_NATS`,
  `SLAB_NATS_STREAM`, `SLAB_NATS_PREFIX`) default to `config.json`'s `nats` block.
- `slab scenario events`, a narrated run of one command for each event the service publishes,
  every type at least once and nineteen events in all, each step naming the events
  `slab events watch` prints for it in another terminal. It ends by deleting its organization's
  document root recursively and then the organization, so it leaves nothing behind, and its
  names are unique to the run, so it runs twice in a row.
- `slab scenario sweeper`, a narrated run of the general sweeper through its metrics in Mimir,
  read through Grafana's proxy to its Mimir datasource (slab's `httpx.Mimir`): the three
  reclaimers' `sweep_passes_total` by outcome and `sweep_backlogged_ratio`, a run-named branch
  deleted recursively, which nudges `files`, then the next export, polled for up to 2m30s,
  showing `files` moved while `outbox` and `inbox` moved only on their interval, the outbox's
  retention, and the PromQL to run in Grafana's Explore. `config.local.json` sets
  `sweep.outbox_age` and `sweep.inbox_age` to `2m` for the local stack, so the outbox reclaimer
  has work there; `config.json` keeps `168h`. `slab scenario storage`'s Sweep step says the
  sweep runs as the general sweeper's `files` reclaimer.
- NATS 2.15 with JetStream in the compose file (`compose/nats/`, on 4222, `NATS_PORT` to move
  it), started and stopped with the `db:` and `stack:` tasks; the integration task runs it on
  4223 in its own project, and its harness reaches the stream (`integration.Subscribe`), the
  database (`integration.Database`), and a severable broker (`Options.NATS`) beneath the API.
- Object storage: the `storage` configuration block (`APP_STORAGE_*`, go-storage's), an Azure
  Blob Storage provider through `go-storage/azureblob`, Azurite in the compose file, and blobfs
  with `blobfs/postgres` for the file tree's rows, its migration set (`blobfs`) run beneath the
  service's own (`app`). The object store starts in the pool's layer, beside it.
  `/readyz` lists the `storage` check.
- The storage admin service under `/admin/storage`: `GET /diagnostics` (whether a live probe
  succeeds, the container, the provider's longest key) and `POST /container`, which creates the
  configured container when it is missing.
- The organization logo, `PUT`, `GET`, and `DELETE /api/organizations/{id}/logo`: a raw PNG,
  JPEG, WebP, or GIF body of at most 1 MiB (415 for any other type), stored through blobfs and
  bound by the `organization_image` table, one active per organization; the `GET` is served
  `no-cache` and revalidates by the object's `ETag` and `Last-Modified`. The image row is
  inserted only once its file completes, in the activation's transaction, so a write that stops
  partway leaves a plain pending row the sweep reclaims, never an image that would block the
  organization's delete. The organization path
  read moved to `GET /api/organizations/lookup?path=…`.
- The document domain under `/api/documents/{org}`: each organization's hierarchy of directories
  and files over blobfs, rooted at a document root its first write creates and bound by the
  `organization_directory` table. Directory create, read with its `status` (`active` or
  `deleting`), cursor-paged listings, moves, and deletes; file uploads (`POST
  /directories/{id}/files?name=…`) of at most 10 MiB, metadata, downloads as an attachment
  (`private, no-cache`, 304 on `If-None-Match` and `If-Modified-Since`), moves, and deletes. An id
  outside the organization's root is 404. The moves and the deletes take the row's version in
  `If-Match`; a recursive directory delete marks the branch deleting and answers 202 with the
  directory's read as its `Location`, its listings 404 and its writes 409 until the sweep removes
  it.
- The sweep: go-database's general sweeper (`sweep.Sweeper`), the `sweeper` node, running three
  reclaimers. `files` is blobfs's sweep, finishing the branches a recursive delete marks and
  reclaiming uploads and deletes left unfinished past the stale age; each recursive delete
  nudges it. `outbox` and `inbox` are go-messaging/postgres's `OutboxRetention` and
  `InboxRetention`, deleting the published outbox rows and the handled inbox rows past their
  ages; an unpublished or quarantined outbox row is never deleted. Every reclaimer is due at
  startup and on the interval, and runs passes of the batch while a pass reports more, for at
  most one interval per cycle. Each cycle claims the session advisory lock `sweep.<name>`
  without waiting, so two replicas never run the same reclaimer's cycle at once, and the lock
  registry (`data/locks.go`) records the `sweep.` prefix. A failed pass is logged at warn
  without failing the service. Once the service drains, it finishes the pass in flight and runs
  no further one. The `sweep` configuration block (`APP_SWEEP_INTERVAL`, `APP_SWEEP_BATCH`,
  `APP_SWEEP_STALE_AGE`, `APP_SWEEP_OUTBOX_AGE`, `APP_SWEEP_INBOX_AGE`; 30s, 100, 1h, 168h,
  168h), whose interval and batch every reclaimer shares and whose non-positive ages fail
  startup naming the key, and the `sweeper` check on `/readyz`.
- The sweep's metrics: the counter `sweep.passes`, by `sweep.reclaimer` (`files`, `outbox`,
  `inbox`) and `sweep.outcome` (`error` when the pass failed, else `more` when it reported
  more, else `drained`), and the gauge `sweep.backlogged`, per `sweep.reclaimer`, 1 while the
  reclaimer's last pass reported more, else 0.
- The quiesce gate: the schema-changing admin verbs (`up`, `down`, `steps`, and the state reset)
  hold it exclusively and each sweep pass holds it shared, so the two never run at once and a
  state reset never deadlocks with a pass (SQLSTATE 40P01). The gate is per process.
- The file protocols both domains run: blobfs's two-phase write with its retry-safe form for
  fixed ids and its two-phase delete (`Store.WriteFile`, `EnsureFile`, `RemoveFile`,
  `RemoveFileID`, `PurgeFile`), promoted to blobfs v0.3.0 from the copies this service staged in
  `data`, and `data.Storage.Serve`, the read of an available file as a `data.Download`, which
  stays the service's.
- The storage seeds: the `default` state stores a logo per organization and acme's document
  tree under fixed `5eed…` ids, so a rerun finds each file and a reset, which leaves the objects
  in the container, writes it again under the same key.
- `slab version`, which prints the module version slab was built at, or `(devel)`.
- `slab scenario storage`, a narrated scenario of the storage end to end, and slab's `org logo`,
  `docs`, and `admin storage` commands.
- The integration tier's storage cases (`TestDocument`, `TestDocumentRefusedUpload`,
  `TestStorageOutage`, `TestDocumentSweep`, `TestSweepAtStartup`, `TestSweepUnderReset`,
  `TestOrganizationLogo`, `TestSeededStorage`),
  the object store relayed through a forwarder (`Options.Storage`) and read beneath the API
  (`integration.Objects`); a failed test prints the service's output.
- Rate limiting on the router-level middleware stack, over
  `github.com/standards-lab/go-web-sdk/middleware/rate-limit`: a client over the configured limit
  (300 requests per minute by default, `APP_RATE_LIMIT_REQUESTS`/`APP_RATE_LIMIT_WINDOW`) gets a
  429 problem document with `Retry-After`; the liveness and readiness probes are exempt.
- `tools/slab`, a narrated-scenario CLI in its own module (`mise run slab -- scenario
  <name>`; see [`tools/slab/README.md`](tools/slab/README.md)): `sqlate` runs the
  library's compile pipeline in process over the repository's own sources; `domain` drives the
  organization domain's full CRUD surface against the running service, reseeded from the known
  reference tree each run, with the create request's trace located in Grafana; `problems` tours
  the service's RFC 9457 problem-response contract, one request per real error condition, each
  with its own trace pointer, resetting first so a run never drifts the seed data. Not a v1
  layer — the architect's own instrument for demos and self-serve exploration.
- Named database states: one file per state under `data/seeds/`, keyed by each domain's seed
  contribution (`organizations`, `logos`, `documents`), with the files a state names under
  `data/seeds/fixtures/`. `default` is the reference tree, a logo for each organization, and
  acme's document tree; `empty` is nothing. `GET /admin/database/states` lists them;
  `POST /admin/database/state` resets the database to one, every migration set reverted and
  applied, the state seeded, and answers with the transition; `POST /admin/database/seed`
  takes an optional `{"state": "…"}` to apply a named set over what is there. Both answer with
  what they stored by seed contribution: the rows commit in one transaction, then the files are
  written. `mise run db:state <state>` runs the reset against the local service.
- The integration tier: the root `integration` package, a harness that runs the built service as
  a subprocess against the compose stack and a `//go:build integration` suite asserting the
  lifecycle, the organization API, the admin mount, and the 503 on a database outage through
  the API; `mise run integration`; the CI job on merge to main and `workflow_dispatch`. The
  harness's runner, forwarder, and client then promoted to go-core v0.4.0
  (`process/processtest`) and go-web-sdk v0.7.0 (`webtest`); the package keeps the service's
  configuration and its admin-mount state control over them.
- The `data` package: the database infrastructure as the domains see it. The session grouped
  with the pattern catalog and the statements registry, the migration set under
  `data/migrations`, the application's pattern namespace (`app.identity`), the seeder behind the
  admin service, the advisory-lock name registry with `Database.Lock`, the lowering from the web
  SDK's query to the library's directives, and the shared status matcher.
- The database admin service, go-database's `admin` package, mounted under `/admin/database`:
  diagnostics, the schema status, the pattern catalog, the statements inventory, the schema
  verbs, and seed. Startup verifies the schema, applies pending migrations, and seeds when
  `admin.seed` (`APP_ADMIN_SEED`) is on.
- The `admin` configuration block with the seed switch, off by default and on in the `local`
  overlay.
- Filter operators on the collection read, `field[op]=value`, and membership from a repeated
  parameter; a malformed filter value answers 400.
- `sqlint.toml` and the `sqlint` tool: the check and CI lint the SQL files.
- The observability compose profile (`mise run otel:up`/`otel:down`): an OpenTelemetry Collector
  alongside a local Loki, Tempo, and Mimir stack and Grafana, provisioned with cross-linked
  datasources (log-to-trace, trace-to-logs, trace-to-metrics, and exemplars once something emits
  them) and a first dashboard of the collector's own pipeline health. `mise run serve` streams
  its stdout to the collector's log receiver over TCP whenever the profile is running, a hard
  dependency accepted as a known limitation and documented in `compose/README.md`, which also
  covers the full stack's wiring.
- The observability configuration block and a composition-root telemetry node wiring the
  service to `go-observability`: its start installs the tracer and meter providers ahead of
  every other lifecycle participant and its shutdown flushes them, bounded to a short timeout,
  after the last one drains; the resource carries `service.name` (a literal, matching the
  collector's own configuration) and `service.version` from the build's VCS revision. The
  middleware chain gains tracing outermost and a request-id source drawn from the request's
  trace id, so the id in a problem document's `request_id` extension, the request logger's
  record, and the correlating log handler's `trace_id`/`span_id` attributes are all the same
  value. `log.format` defaults to `json`, which the collector's log pipeline needed all along.

### Changed

- Pins: go-core v0.15.0, from v0.14.0, go-web-sdk v0.22.0, from v0.20.0, go-messaging/nats
  v0.11.0, from v0.9.0, sqlate v0.9.0 with sqlate/postgres v0.10.0, from v0.8.0 and
  postgres/v0.9.0, and blobfs v0.9.0, from v0.8.0, in both modules. In the base module,
  go-messaging v0.11.0 with postgres/v0.8.0, from v0.9.0 and postgres/v0.7.0, go-database v0.14.0
  with postgres/v0.8.0, from v0.13.0 and postgres/v0.7.0, blobfs/postgres v0.7.0, from v0.6.1,
  go-observability v0.5.0 with otlp/v0.5.0, from v0.4.0, go-storage v0.9.0 with azureblob/v0.8.0,
  from v0.8.0 and azureblob/v0.7.0, go-web-sdk's middleware/rate-limit v0.6.0, from v0.5.0,
  sqlate/sqlint v0.5.1, from v0.5.0, go.opentelemetry.io/otel with its metric API and metric SDK
  v1.48.0, from v1.47.0, go.opentelemetry.io/proto/otlp v1.12.0, from v1.11.1, and
  google.golang.org/grpc v1.86.0, from v1.85.0. In slab's, go-cli-sdk v0.5.0, from v0.4.0,
  golang.org/x/sys v0.51.0, from v0.50.0, and golang.org/x/term v0.49.0, from v0.48.0. CI's
  jdx/mise-action v5.6.0, from v5.4.0, and the compose images Grafana 13.4.0, Tempo 3.1.2, and
  opentelemetry-collector-contrib 0.167.0, from 13.3.2, 3.1.1, and 0.166.0. The mise tools Go
  1.27.5, golangci-lint 2.16.0, and marathon 0.27.0, from 1.27.4, 2.15.0, and 0.25.0. Their own
  changes are in their CHANGELOGs.
- A listing's page past the last reports the collection's `total`, with no items, for
  organizations and for documents, through sqlate v0.9.0 and blobfs v0.9.0. It omitted `total`
  before.
- A JSON command body whose text is not valid Unicode, holding invalid UTF-8 or an unpaired
  surrogate escape such as `\ud800`, answers 400, through go-web-sdk v0.22.0's `DecodeJSON`. The
  service read that text as U+FFFD before. slab's `problems` scenario shows it in a new step,
  Invalid Text.
- The `nats` block takes the connection's credentials, through go-messaging/nats v0.11.0: `user`
  and `password`, `token`, or `creds_file` (`APP_NATS_USER`, `APP_NATS_PASSWORD`,
  `APP_NATS_TOKEN`, `APP_NATS_CREDS_FILE`). More than one form, or a user or password without the
  other, fails startup. The password and the token belong in the secrets layer.
- The base module's indirect github.com/pierrec/lz4/v4 is v4.1.35, from v4.1.28, through
  go-storage/azureblob v0.8.0. The author of lz4 retracted v4.1.28 because `Reader.WriteTo` dropped
  data after a partial `Read`.
- The request metrics no longer carry `server.address` or `server.port`, which came from the
  client's `Host` header, through go-observability v0.5.0. The `http.server.request.body.size` and
  `http.server.response.body.size` histograms are recorded only when the
  `OTEL_GO_X_HTTP_METRICS_OPTIN` environment variable lists them, comma-separated. The
  request-duration histogram is still recorded by default.
- A request's server span carries its query string as `url.query`, through otelhttp v0.73.0, which
  go-observability v0.5.0 requires. The values of `sig`, `X-Amz-Signature`, `X-Amz-Credential`,
  `X-Amz-Security-Token`, and `X-Goog-Signature`, the parameters that sign a URL, are replaced with
  `REDACTED`; every other value is recorded as sent.
- The development collector batches traces, metrics, and logs with the `queue_batch` processor at
  its defaults, in place of `batch`, which the collector deprecates. A batch is still sent at 8192
  items or after 200 ms.
- `currency` and `upgrade` also cover each module's `toolchain` line, which `upgrade` removes, and
  its Go tool modules, such as sqlint, through the `scripts/currency.sh` shared with sqlate.
- Pins: go-core v0.14.0, from v0.12.0, go-web-sdk v0.20.0, from v0.18.0, go-messaging/nats
  v0.9.0, from v0.3.0, and sqlate v0.8.0 with sqlate/postgres v0.9.0, from v0.7.0 and
  postgres/v0.8.0, in both modules. In the base module, go-messaging v0.9.0 with postgres/v0.7.0,
  from v0.3.0 and postgres/v0.4.0, go-database v0.13.0, from v0.12.0, blobfs/postgres v0.6.1,
  from v0.6.0, sqlate/sqlint v0.5.0, from v0.4.0, and nats.go v1.56.0, from v1.55.0. CI's
  jdx/mise-action v5.4.0, from v5.2.10, and the compose images Grafana 13.3.2, Loki 3.7.11,
  Mimir 3.2.7, and opentelemetry-collector-contrib 0.166.0, from 13.3.1, 3.7.10, 3.2.6, and
  0.165.0. Their own changes are in their CHANGELOGs.
- Every event is raised with an empty `event.RaiseOptions`, go-core v0.13.0's new trailing
  argument, so it carries no extension attributes and is unchanged.
- Each package's unit tests sit in its `test/` directory as an external test package
  (`<pkg>/test/*_test.go`), in both modules; `integration/` stays. A test that reads a file the
  module ships finds it from the module's root, never through a `../` path. No behavior changes.
- The check runs as step scripts in `scripts/check/` (`go.sh`, `sqlint.sh`, `lints.sh`), which
  `mise run check` runs in turn. `mise run build` builds `bin/server` and `bin/slab`.
- Agent tasks live in `.agent/mise-tasks/`, loaded only by the `agent` profile (`mise.agent.toml`,
  under `MISE_ENV=agent`): one task per check step, and `test`, `vet`, and `lint`, which are no
  longer a person's tasks. A person's tasks are `check`, `currency`, `upgrade`, `build`, `fmt`,
  `tidy`, `serve`, `integration`, `slab`, and the `db:`, `otel:`, and `stack:` tasks.
- `currency` and `upgrade` run `scripts/currency.sh`, the script go-messaging and go-ai share, in
  its `report` and `upgrade` modes; `upgrade` also moves the workflows' action pins, image tags,
  and Dockerfile pins and skips a pin the `HOLDS` list in `mise.toml` names.
- Pins: go-web-sdk v0.18.0, from v0.17.0, sqlate/postgres v0.8.0, from v0.7.0, and
  go-messaging/postgres v0.4.0, from v0.3.0. Their own changes are in their CHANGELOGs.
- Pins: go-core v0.12.0, from v0.11.0, go-web-sdk v0.17.0, from v0.16.0, sqlate v0.7.0 with
  sqlate/postgres v0.7.0, from v0.6.1 and postgres/v0.6.0, blobfs v0.8.0, from v0.7.0, and
  go-messaging/nats v0.3.0, from v0.2.0, in both modules. In the base module, go-web-sdk's
  middleware/rate-limit v0.5.0, from v0.4.0, blobfs/postgres v0.6.0, from v0.5.0, go-database
  v0.12.0 with postgres/v0.7.0, from v0.11.0 and postgres/v0.6.0, go-messaging v0.3.0 with
  postgres/v0.3.0, from v0.2.0, go-observability v0.4.0 with otlp/v0.4.0, from v0.3.0, and
  go-storage v0.8.0 with azureblob/v0.7.0, from v0.7.0 and azureblob/v0.6.0. In slab's,
  go-cli-sdk v0.4.0, from v0.3.0. Their own changes are in their CHANGELOGs.
- The composition root declares each node's order and membership where it defines it:
  `graph.After` on the node's `Define` line, in place of `s.After` in its constructor, and the
  sweeper and the relay join the `reactors` group with `graph.In`, so `Nodes.Reactors` is a
  `*graph.Group`, where it was a `[]graph.Ref`. `App.Roots` names the root set, the server and
  the reactors group; the config, logger, and schema nodes, roots of their own before, are
  reached through the server's uses. `App.Run` runs the service as go-web-sdk's `web.Service`
  over that set and takes `stderr`: a Build failure is written there as
  `service failed: <error>`, in place of a `service failed` log record, since the logger node
  may be what failed. A startup, runtime, or shutdown failure is still logged as
  `service failed`.
- A Monitored node's runtime failure (the server's, the sweeper's, or the relay's) names its
  node: the run ends as `run: <node>: <error>`, where it was `run: <error>`. slab reports such a
  failure while a command or a scenario step runs on one line,
  `slab <command path>: run: <node>: <error>`, in place of `context canceled` followed by
  `run: <error>`.
- Pins: go-core v0.11.0, from v0.10.0, in both modules. In the base module, go-web-sdk v0.16.0
  with middleware/rate-limit v0.4.0, go-database v0.11.0 with postgres/v0.6.0, go-storage
  v0.7.0 with azureblob/v0.6.0, go-observability v0.3.0 with otlp/v0.3.0, and
  google.golang.org/grpc v1.85.0. In slab's, go-cli-sdk v0.3.0, go-web-sdk v0.16.0, sqlate
  v0.6.1 with sqlate/postgres v0.6.0, and nats.go v1.55.0. Their own changes are in their
  CHANGELOGs.
- The document upload, the file delete, and the seeded document files run on blobfs v0.7.0's
  completion and delete hooks: `Store.WriteFile` and `Store.EnsureFile` with `OnComplete`, run
  in the completion's transaction, only when the call completes the file, and `Store.RemoveFile`
  with `AtVersion` and `OnDelete`, run in the transaction that leaves the file deleting and
  skipped by a retry. Their events are unchanged in type, subject, data, and transaction, and a
  seed write that finds its file there emits nothing, as before. A hook's failure is wrapped
  `data: ... file <id>: the hook: ...`, where it was `sdk: ...`.
- Pins: blobfs v0.7.0 and blobfs/postgres v0.5.0, from v0.6.0 and v0.4.0, in the base module, and
  blobfs v0.7.0 in slab's, for the completion and delete hooks; their own changes are in their
  CHANGELOGs.
- Event types are named `<service>.<domain>.<operation>` for an operation on the domain itself
  (`web-service.organization.created`) and `<service>.<domain>.<element>.<operation>` for one on
  a sub-element (`web-service.document.file.uploaded`), superseding the four-token
  `<service>.<domain>.<entity>.<past-tense verb>`; still no version suffix before v1. Seeds and
  the state reset now emit, where the convention had the admin layer emit nothing, and every
  command emits, where only the document upload did.
- The general sweeper replaces the sweep worker: blobfs's sweep is the sweeper's `files`
  reclaimer, beside the outbox and inbox retention, where it ran on a standalone worker with a
  wake of its own. A failed pass is logged at warn as `"sweep pass failed"`, with the reclaimer,
  whether it reported more, its duration, and the error, for every reclaimer; the worker's
  `"sweep pass refused"` is gone. A `files` pass that did work or was refused is still logged
  with its counts and whether it reported more, now at info as `"sweep pass"`, where a refused
  pass was logged at warn with its error; the error is in the `"sweep pass failed"` record.
- Pins: sqlate v0.6.1 and sqlate/postgres v0.6.0, from v0.5.0 and postgres/v0.5.0, for the
  sweeper's non-blocking claim (`TryLocker`) and migrate's lock wait, which no longer deadlocks
  a concurrent index build when two replicas start on an empty schema; go-database v0.10.0, from
  v0.9.0, for the `sweep` package; and go-messaging/postgres v0.2.0, from v0.1.0, for
  `OutboxRetention`, `InboxRetention`, and the two retention indexes its migration set builds
  concurrently. go.opentelemetry.io/otel and its metric API become direct requirements, and
  go.opentelemetry.io/proto/otlp v1.11.1 and google.golang.org/grpc v1.84.0 move from indirect
  to direct for the integration test's OTLP receiver. Their own changes are in their
  CHANGELOGs.
- Pins: go-database v0.9.0, from v0.8.0, for `admin.Options.OnReset`, the hook a state reset
  runs after its apply and before its seed; its own changes are in its CHANGELOG.
- slab runs on go-cli-sdk v0.2.0, in place of cobra and pflag, with a composition root modeled
  on go-cli-sdk-template's. Help, a parent run with no or an unknown subcommand, and every usage
  error exit 2; help exited 0 and a usage error 1 before. Input a command refuses before it
  sends, such as a malformed `--body`, is a usage error. A command builds only the settings and
  client it declares, so help, the scenario listing, and `version` read no configuration. Every
  root flag has a `SLAB_*` variable, which the flag overrides wherever it is given on the command
  line; `SLAB_REPO` and `SLAB_NO_COLOR` are new. A problem response prints nothing on stdout and one
  report on stderr: `slab <command path>: `, then every member of the document on its own line.
- slab's scenarios run on go-cli-sdk's scenario runner, from the `tools/slab/scenarios`
  package, as `slab scenario <name>`; the root's help and `slab scenario`'s help both end with
  the listing, which gives each scenario's name, summary, and the nodes it uses. The service
  and Grafana are need nodes, probed before the first step: a run with either down fails at
  start, exit 1, naming the mise task that brings it up (`mise run serve`, `mise run db:up`,
  or `mise run otel:up`). A failed step reads `slab scenario <name>: step <i> (<intent>): …`. Only
  the blocks are colored, never a heading, a note, or a caption. An SQL block bolds keywords,
  dims `--` and `--|` comment lines, and colors sqlate's `{{…}}` markers. SQL, JSON, and table
  blocks are set off by a blank line before and after. `style.JSON` returns JSON that breaks
  partway unchanged and uncolored.
- Pins: go-core v0.10.0, from v0.9.0, and go-web-sdk v0.15.2, in both modules; their own
  changes are in their CHANGELOGs.
- Pins: go-messaging v0.2.0, go-messaging/postgres v0.1.0, and go-messaging/nats v0.2.0 in the
  base module, and go-messaging/nats v0.2.0 with nats.go v1.54.0 in slab's; they bring nats.go
  v1.54.0 to the base module and move its klauspost/compress to v1.20.0.
- The sweep runs on go-core's `reactor` package: the sweeper, its wake, and the sweep worker use
  `reactor.Reactor`, `reactor.Wake`, and `reactor.Draining`, and the quiesce gate is
  `reactor.Gate`. The sweeper's cancel-after period is `reactor.CancelWithin` of the shutdown
  timeout, half of it, as before. Grafana moves to 13.2.4.
- Every time the API's JSON carries (an organization's, a directory's, and a file's
  `created_at` and `updated_at`) is in UTC, ending in `Z`, whatever zone the process runs in. It
  carried the host's offset before. The UTC guarantee comes from the libraries' releases, which
  both modules now require: go-core v0.7.0, sqlate v0.5.0 with postgres/v0.5.0 and
  sqlint/v0.3.0, go-database v0.8.0 with postgres/v0.5.0, go-web-sdk v0.15.1 with
  middleware/rate-limit v0.3.0, go-observability v0.2.0 with otlp/v0.2.0, go-storage v0.6.0
  with azureblob/v0.5.0, and blobfs v0.6.0 with postgres/v0.4.0; their own breaking changes are
  in their CHANGELOGs.
  - The log records' times are in UTC too, through go-core's logger.
  - The migration history's `applied_at` becomes `timestamp with time zone`, altered in place
    by sqlate's postgres dialect on the first schema run after the upgrade.
  - The telemetry node's shutdown releases the exporters when its start failed or never ran,
    through go-observability's own `Shutdown`, where it skipped them before.
  - The rate limit keys an IPv4-mapped IPv6 client by its IPv4 address (httprate v0.16.1,
    through rate-limit v0.3.0), where every such client shared one counter.
  - The integration tier runs every service process in `Asia/Kolkata`, +05:30 all year
    (`integration.ServiceZone`), and `TestJSONTimesUTC` asserts the API's times end in `Z`.
- The compose stack builds every service from its own `compose/<service>/Dockerfile`, whose
  `FROM` line is the service's one image pin, with its configuration (the observability YAML and
  Grafana's provisioning) baked in and, for Postgres, Azurite, and Grafana, its `HEALTHCHECK`.
  Stacks start with `up -d --wait --build`. The mise service tasks are renamed group first:
  `db:up`, `db:down`, `db:reset`, `db:state`, `otel:*`, and `stack:*`. Postgres's user,
  password, and database are fixed at `app` in its Dockerfile, so `POSTGRES_USER`,
  `POSTGRES_PASSWORD`, and `POSTGRES_DB` no longer override them. CI's `integration` job runs
  `mise run integration`, which prints the stack's logs on a failure. `mise run currency` reports
  a `FROM` line behind its image's latest tag.
- The composition root runs on go-core v0.6.0's dependency graph, which it requires with
  go-web-sdk v0.15.0 and go-storage v0.5.0; those libraries' own breaking changes are in their
  CHANGELOGs. `internal/app` describes the service as one graph, with a handle on each node in
  the exported `Nodes` value; each layer file defines its nodes in its define function. A node's
  part in the lifecycle is inferred from its value's methods, so nothing registers with the
  coordinator, and its order from the nodes it uses: telemetry first, the database and the object
  store together, the schema after both, the sweeper after the schema, and the server last, alone
  in the top layer. The drain runs in reverse, so the server drains first. `app.New` only
  describes the graph and cannot fail, so `cmd/server` no longer reports `app init failed`;
  `App.Run` builds it, and a constructor's error exits 1 as `service failed`, naming the node.
  `App.Graph` and `App.Nodes` let a caller observe the build or replace a node before `Run`.
  Adding a service is defining a node in its layer's define function; a reactor's node also
  joins `Nodes.Reactors`.
  - The configuration embeds go-core's `lifecycle.Config`, so `shutdown_timeout`
    (`APP_SHUTDOWN_TIMEOUT`, 10s) keeps its key, default, and error texts.
  - Telemetry is a graph node beneath every other lifecycle participant: its start installs
    the providers before any starts, and its shutdown flushes them after all have stopped.
  - The sweep's wake has no readiness of its own, so `/readyz` gains no check for it.
  - `/healthz` and `/readyz` are unchanged: `/readyz` reports `lifecycle`, `database`,
    `storage`, `schema`, and `sweeper`, in that order.
- The storage suite's closing releases, validated together: go-core v0.5.0, go-web-sdk v0.14.0
  with middleware/rate-limit v0.2.0, go-database v0.7.0 with postgres/v0.4.0, go-storage v0.4.0
  with azureblob/v0.4.0, and blobfs v0.5.0 with postgres/v0.3.0:
  - go-web-sdk's `PathUUID` refuses a malformed path id (`sdk.PathID`, promoted).
  - `middleware.Recoverer` answers a handler's panic with a logged 500.
  - A listing omits `total` only when it did not count. Before its first write, a document
    root's alias lists an empty page, counted on the first page as an empty root's is.
  - A download whose object fails to open answers `no-store`, with none of the file's headers.
  - `POST /admin/database/state` with an empty state resets to the configured seed.
  - Every configuration file decodes strictly: an unknown key fails the load.
  - The schema's startup checks every statement once, through the seeder, before it seeds.
    The separate `verify` step is removed.
- When a logo replacement or delete commits and its purge then fails, the request succeeds and
  logs the failure at warn; the stale reclaim finishes the file.
- A logo seed that loses its activation to another logo leaves that logo and retires its own
  file, with no error.
- An upload whose body fails answers 400, no longer a lost database connection's 503.
- Timeouts follow the Go convention. The server's read and write timeouts are `30s`. An upload
  or a download sets its own connection deadlines from its body's size and
  `server.transfer_rate` (64 KiB/s), the slowest pace a client is allowed: a slower upload
  answers 408 (`data.ErrBodyTimeout`), and a slower download ends short. `try_timeout` is `5s`
  and bounds one operation: a download's body resumes past it, and `storage.read_idle_timeout`
  (`30s`) cuts off a store that stops sending. A store that stalls on every try is refused with
  a 503 after about 26s, inside `write_timeout`. `max_retries: 1` moves from `config.json` to the
  `local` overlay and the integration harness.
- The seeder verifies every store registered on the database, including a store that seeds
  nothing: `data.Database.Register` takes the store's verifier beside its statements, and
  `data.NewStorage` takes the database and records blobfs's store, so no store can be left out
  of the check. `NewSeeder` takes no verifier list; `Contribution.Verifiers` and the domains'
  `Service.Verifier` are removed.
- Before its first write, a document root's alias refuses a bad sort, filter, or cursor with 400,
  as a real root does.
- A directory read and an empty directory's delete run their scope check in their own
  transaction. The logo's organization check is a key lookup.
- CI runs slab's vet, `go mod tidy -diff`, tests, and golangci-lint.
- golangci-lint's `testpackage` check fails on any white-box test file except `export_test.go`,
  which may only export a clock or probe hook; every test drives the exported API from `<pkg>_test`.
- The storage libraries this service validated before them: blobfs v0.4.0 with postgres/v0.3.0,
  go-storage v0.2.1 with azureblob/v0.2.0, go-web-sdk v0.12.0, and go-database v0.6.2, the
  promotions and resolution items of `v1.storage.suite`:
  - A lost container is a 503 on every storage operation, a download's read included, which
    answered 404 before; go-storage's `ErrContainerNotFound` replaces the service's workaround.
  - A file's own delete and a branch's are told apart by blobfs's `DeletingError`, with no
    re-read, the same details on the wire. A name a hidden deleting row holds answers 409 "the
    file is being deleted" (or the directory's), no longer "an entry with that name already
    exists".
  - The sweep worker runs blobfs's `SweepUntilDone` over its gated pass.
  - A download's `Content-Disposition` is go-web-sdk's `Attachment`, which carries a name
    holding a `%` in `filename*`.
  - Every error writer logs the cause of a 5xx through the service's logger, a 503 at warn and
    a client that hung up at debug.

- `admin.seed` (`APP_ADMIN_SEED`) names the state whose set applies at startup and on a
  bodyless seed, the way a deployment initializes its data; empty names none. The `local`
  overlay names `default`.
- The integration harness's `Reset` is one call to the state operation, and its `Options.Seed`
  is a state name.
- The organization domain runs on authored SQL: one `.sql` file per statement under
  `domain/organization/statements`, compiled by sqlate at construction and verified against the
  live schema at startup. Commands validate themselves on the entity types.
- Edit is `PUT /api/organizations/{id}`, full replacement; transfer requires the `parent_id`
  key, null meaning the root.
- The composition root is one file per layer under `internal/app`, as go-web-sdk-template
  v0.6.0 ships it.
- Pins: go-core v0.6.0, go-database v0.7.0 with postgres/v0.4.0, go-web-sdk v0.15.0 with
  middleware/rate-limit v0.2.0, sqlate v0.4.1 with postgres/v0.4.0, go-storage v0.5.0 with
  azureblob/v0.4.0, and blobfs v0.5.0 with postgres/v0.3.0.
- The database admin verbs act on migration sets by name: `down`, `steps`, and `force` name
  the set in their body (400 when it is missing or undeclared), and the schema status reports
  each set. The state reset requires `"confirm": true`.
- Every 409 carries a curated detail naming its kind, never the error's text: "an entry with that
  name already exists", "the directory is not empty", "the directory is being deleted", "the
  file is being deleted", "the file is referenced", or "the request conflicts with the current
  state".
- The seeder composes the domains' seed contributions: each domain seeds its own tables with
  its own statements, rows in the seed's transaction (`data.Seed`) and stored files after it
  commits (`data.FileSeed`).
- A logo `PUT` answers 201 with the new file's `{"id"}` and no version, whether or not it
  replaced a logo; the logo routes take no `If-Match`, the last write winning.
- The document root's owner row goes with its directory through a cascading foreign key, so the
  sweep needs no hook into the document domain.
- The error matchers return a `web.Problem`: `data.Status`, the database admin mount's
  matcher, and the organization domain's matcher are `web.ProblemMatcher`s, each answering a
  `Problem` carrying only the status, where they answered a bare status before.
- `RegisterHealth` takes the not-ready problem and is called with the zero `Problem`: the
  readiness answer keeps the SDK's defaults (type `about:blank`, status 503 with its status
  text as the title, the generic detail, the `checks` member) because the service names no
  problem type of its own yet.
- On the wire, an unmatched path and a wrong method answer as RFC 9457 problem documents
  instead of `net/http.ServeMux`'s plain text. go-web-sdk v0.8.0 changed the router's
  fallbacks; this service's code does not control it.

### Removed

- `cmd/db` and golang-migrate: migrations and seeding are library mechanisms the composition
  root triggers, and the admin mount exposes the former verbs.
- The `internal/infrastructure`, `internal/domain`, and `internal/reactors` packages.
- `sdk.IfMatch`, promoted to go-web-sdk v0.6.0 with the strict body decode, and `sdk.PathID`,
  promoted to go-web-sdk v0.13.0 as `PathUUID`.
- The reactor and the quiesce gate `sdk` staged (`reactor.go` and `gate.go`), promoted to go-core
  v0.9.0's `reactor` package.
- `sdk.WriteFile`, `sdk.EnsureFile`, and `sdk.RemoveFile`, the file protocols with hooks `sdk`
  staged (`blobfs.go`), promoted to blobfs v0.7.0 as `OnComplete` and `OnDelete`.
- `data.Storage.SweepWorker`, the sweep's standalone worker, and its wake node, superseded by
  go-database's general sweeper.
- `slab demo` and `slab list`, superseded by `slab scenario`, along with slab's own scenario
  runner and its `env` package; and the `--tempo`/`SLAB_TEMPO` setting, which nothing read.

[Unreleased]: https://github.com/standards-lab/go-web-service/commits/main
