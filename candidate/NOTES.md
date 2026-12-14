# Choices

- The service takes a DTO as input (`CreateEnrichmentRequest`, `ListEnrichmentsRequest` in `enrichment/dto.go`). It separates the input validation (`Validate`) from the conversion to the model (`toEnrichment`), and keeps the service methods short, with few parameters.

## US1

- `List` has a maximum page size (`MaxListLimit` = 100). Without it, a client could ask for a huge quantity of enrichments: the repository would load them all and the API would send them all to the client, which adds a lot of latency.

## US2.1

- I upgraded the proto message `ListEnrichmentsRequest` with an `optional Status status` field to filter by status. The filter is optional: when it is not set (a `nil` pointer in Go and in the DTO), all the enrichments are listed. An explicit `STATUS_UNSPECIFIED` or an unknown status is rejected with `InvalidArgument`, so it is never silently treated as "no filter".

## US3

- I chose a hit rate of 0.3 for the gamertag (`gamertagHitRate` in the `gamma` provider), lower than for the email (0.4 to 0.6) and the phone (0.5), because I think a gamertag is rarer to find.

# US4

```sh
make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_DONE        34
STATUS_FAILED      66
error "provider alpha: insufficient credits": 28
error "provider beta: insufficient credits": 38
```


The output server display:
```sh
...
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_EMAIL]
2026/12/14 00:00:20 INFO enrichment created id=7b5515a3-b71d-48bb-9045-e545f7e1fa3f
2026/12/14 00:00:20 INFO creating enrichment fields="[FIELD_EMAIL FIELD_PHONE]"
2026/12/14 00:00:20 INFO enrichment created id=24e4a92b-2144-46e0-a028-fc4107bc40ac
2026/12/14 00:00:20 INFO creating enrichment fields="[FIELD_EMAIL FIELD_PHONE]"
2026/12/14 00:00:20 INFO enrichment created id=83bde2eb-01b7-4f78-8c64-adfca262c1fc
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_EMAIL]
2026/12/14 00:00:20 INFO enrichment created id=71c61e3e-ae71-40d1-ad4b-045c1a9a9c50
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_EMAIL]
2026/12/14 00:00:20 INFO enrichment created id=08a900e7-2af1-469b-be75-9b42da23e1df
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_EMAIL]
2026/12/14 00:00:20 INFO enrichment created id=f006f86b-72f5-4b55-b471-2c936927c788
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_PHONE]
2026/12/14 00:00:20 INFO enrichment created id=b5d0036f-c2af-4d02-b72f-25e0d269fe77
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_PHONE]
2026/12/14 00:00:20 INFO enrichment created id=258f0776-a13e-4363-9056-0466bda310e0
2026/12/14 00:00:20 INFO creating enrichment fields=[FIELD_PHONE]
2026/12/14 00:00:20 INFO enrichment created id=631125e2-2b75-4f8c-9c26-cc7d44185da5
2026/12/14 00:00:20 INFO creating enrichment fields="[FIELD_EMAIL FIELD_PHONE]"
2026/12/14 00:00:20 INFO enrichment created id=0e7c9e4e-5f69-4f6b-845e-9aa9fdca363b
...
```

If I change the different hit ratio to 1, it results of a 100% failure.

```sh
make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_FAILED      83
STATUS_DONE        17
error "provider alpha: insufficient credits": 58
error "provider beta: insufficient credits": 25

...

➜  make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_FAILED      100
error "provider alpha: insufficient credits": 57
error "provider beta: insufficient credits": 43
```

The current given ratio result a of a FAILED/DONE ratio around 17/83. about 85% of a 100-enrichment load fails with 10 credits per provider.

```sh
make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_FAILED      84
STATUS_DONE        16
error "provider alpha: insufficient credits": 45
error "provider beta: insufficient credits": 39

...

➜  make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_FAILED      82
STATUS_DONE        18
error "provider beta: insufficient credits": 37
error "provider alpha: insufficient credits": 45

...

➜  make load
go run ./cmd/load -n 100
created 100 enrichments, waiting 3s...
STATUS_DONE        17
STATUS_FAILED      83
error "provider beta: insufficient credits": 37
error "provider alpha: insufficient credits": 46
```

- The waterfall is still bounded by the total credits. With 10 credits per provider, at most about 20 calls can return data.
- An empty credit pool fails the whole enrichment instead of moving to the next provider: when alpha has no credit left, an enrichment that asks for an email is `FAILED`, even though beta can also find emails.
- Beta spends credits on data nobody asked for: it always looks for the email and the phone, even when only the phone is missing, and the email it finds is then discarded. It is minor: as beta comes after alpha, it does not change much for the emails.

## What I would do for US4

- Skip a provider whose credit pool is empty and move to the next one, and check the balance **before** calling the provider, so no call (up to 10 s with real APIs) is wasted.
- Beta should only look for the missing fields: today it can spend a credit on an email nobody asked for. This does not raise the hit rate, but it saves credits, so more enrichments can be paid and fewer end `FAILED`.
- With real data (hit rate, cost, quality and latency per provider and field), optimize the order of the waterfall. For example, for email + phone, calling beta first can find both in one call. It is close to US5.

# Trade-offs

# Tests

- I use mocks to test each unit without its real dependencies (Postgres, NATS), and to check how it calls them. Mocks are generated with Docker from `.mockery.yaml` into `gen/mocks/` (`make mock-gen`, `make mock-clean`), so no local mockery install is needed.
- Unit tests use mocks generated by [mockery](https://github.com/vektra/mockery) (testify template), so nothing needs Postgres or NATS:
  - the service is tested with mocks of `Repository` and `Publisher`;
  - the gRPC server is tested with mocks of `Service` and of the gRPC stream (`ServerStreamingServer`).
- I added end-to-end tests in `tests/e2e` (`make test-e2e`, with the stack started by `make run`). They call the real gRPC API for the 4 operations (create, get, list, delete) and wait for the workers to finish the enrichment. They use the `e2e` build tag, so `make test` only runs the fast unit tests.

# Possible improvements

- I would move the repository implementation (`enrichment/postgres.go`) into an infrastructure layer, so the domain package no longer depends on `pgx` (dependency rule of the hexagonal architecture).
- I would add integration tests for the repository, with a Postgres started through testcontainers for example.
- (US1) I would prefer cursor pagination over `LIMIT/OFFSET`: with an offset, Postgres still reads all the rows before the offset, then skips them, so pages get slower the further you go. A cursor (the `created_at` and `id` of the last item) lets Postgres jump directly to the next page with the index.
- (US2) I would add a transactional outbox. Today `Create` inserts the enrichment in Postgres, then publishes to NATS: the two are not atomic, so if the publish fails the enrichment is saved but never processed (it is marked `FAILED` as a workaround). With an outbox, the repository writes the message to an `outbox` table in the same transaction as the enrichment, and a relay publishes it to NATS until it succeeds. The workers must then be idempotent, because a message can be delivered twice and each provider call can cost a credit.
- (US4) If a real provider offers a bulk API, I would batch the calls: each worker collects the enrichments waiting for its provider, then calls the provider once for all of them every N seconds (or as soon as the batch is full), instead of one call per enrichment. It cuts the number of slow calls (up to 10 s each). The cost is that a single enrichment can wait up to N seconds before its call, so N must stay small.


# (US5) Which functional system or workflow would you consider to let users choose their own waterfall?

The waterfall order comes from `Steps`. A custom waterfall can be, for each field, an ordered list of providers. For example, email: beta → alpha; phone: beta. If the user has not created a custom waterfall, the default one is used.

The custom waterfall is stored as JSON in a dedicated table linked to the user (or tenant) account: a `waterfall` table (owner, name, steps as `jsonb`). A `waterfall` `jsonb` column on the `enrichment` table keeps a snapshot of the waterfall used, and a new port, `WaterfallRepository`, is used by the service when an enrichment is created.

`waterfall.First` and `Next` take the enrichment's steps instead of the global `Steps`, which becomes the default. The workers and NATS subjects do not change. The proto gets `CreateWaterfall` and `ListWaterfalls`, an optional `waterfall_id` in `CreateEnrichmentRequest`, and the `Enrichment` message returns the waterfall used.


