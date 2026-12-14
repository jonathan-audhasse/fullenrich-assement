# Technical test - Back end

## Context
At Fullenrich, the core of our product is the *enrichment*, meaning we find contact data (email, phone, ...) of a person.

Your goal is to build **FullEnrich light**: an enrichment service close to what
we run in production. It has the same main parts: a gRPC API that receives the
enrichments, a *waterfall* of providers called one after the other through
workers, and a pool of credits per provider. The project gives you the skeleton,
you complete it.

When the client creates an enrichment, it asks for one or more **fields**
(`email`, `phone`). The providers that can find these fields are called in the
waterfall order.

### What we expect from you

- **Follow the architecture.** The project uses a hexagonal architecture.
- **Own your code.** You can use AI. You must be able to explain each line and
  each choice in the interview.
- **Be critical.** Run the project and look at the results. If something looks
  wrong, even outside your tasks, tell us.
- **Decide and explain.** Write your choices, trade-offs and questions in `NOTES.md`.
  An argued answer is worth more than a lot of code.
- **Keep it simple.** No abstraction that the test does not need.

## Global Workflow

```
gRPC client ──> API ──> enrichment table (PENDING)
                 │
                 └─ NATS "enrichment.alpha" ──> alpha worker ──> NATS "enrichment.beta" ──> beta worker
                                                    │                                         │
                                                    └──── updates the enrichment table ◄──────┘
```

> **NATS** is a lightweight message broker. Services publish messages on a
> *subject* (e.g. `enrichment.alpha`). Services that subscribe to this subject
> receive them.

1. The API saves a new enrichment with the asked fields and send it to the
   first provider of the *waterfall* that can find one of these fields.
2. Each provider runs in its own worker. The worker calls the
   provider and keeps the data found for the asked fields.
3. If an asked field is still missing, the worker sends the enrichment to the
   next provider that can find it. Otherwise, the enrichment is `DONE`.
4. Each provider has a pool of credits (`provider_credit` table). A call costs one
   credit only when the provider returns data.
   The billing (`provider.Bill`) simulates the billing of an external provider:
   we do not control it. **Do not change the billing logic.**

| Provider | Fields         |
|----------|----------------|
| `alpha`  | email          |
| `beta`   | email, phone   |

Example: an enrichment that asks only for `phone` goes directly to `beta`.

Providers are fake: they return random data made with
[gofakeit](https://github.com/brianvoe/gofakeit).


## Setup

Requirements: Go 1.26+, Docker.

```bash
make run       # starts everything, then open http://localhost:8080
```

`make run` starts Postgres and NATS (Docker), the gRPC API, the workers and the
dashboard in one terminal. Ctrl+C stops them. Run it again after a code change.

To run each part in its own terminal:

```bash
make up        # Postgres on localhost:5433, NATS on localhost:4223
make test      # unit tests
make api       # terminal 1: gRPC API on localhost:50051
make worker    # terminal 2: provider workers
make dashboard # terminal 3: test page on http://localhost:8080
```

The dashboard (`cmd/dashboard`) calls the gRPC API. It lets you create, list,
filter and delete enrichments. It only uses the proto
contract: **do not change it**. 

Restart it after `make proto` to see new fields.

Other commands: 
- `make reset` (fresh database), 
- `make proto` (generate Go code from `proto/` with Docker), 
- `make credits` (credits left).

## Duration
Depending on your levels in Golang, databases or back-end architecture, or your usage of AI the implementation can be more or less time consuming.

We consider that having a functional US1.0, US2.0, US3.0, US3.1 and US 5.0 is the bare minimum and we think that 2 hours should be a maximum. If you didn’t have the time to do everything you wanted, just write us what you had in mind, it’ll be sufficient!

## Mindset

The purpose of this test is not to track how fast you can go but more to understand how you understand/solve problems through the usage of your experience(s) and learning(s) as well as technology.

## Your tasks

Keep the code simple and readable.

### Bonus

1. Think about time management, in reality the external APIs can take a until 10 seconds to answer, how would you improve the enrichment waterfall duration for the final user ?
2. Authentication system
3. Tests
4. Feel free to add any feature that could bring more value to your project!

### EPIC 1. Enrichment message

#### US 1.0 As a user, I want a list of the enrichments I've launched

Including:
- The enrichment id
- The contact's fullname
- The fields asked by the client
- The enrichment's status
- The error if there is one
- Dates
- The data found


![Dashboard](docs/dashboard.png)


### EPIC 2. Enrichment endpoints & service

#### US 2.0 As a user, I want to launch enrichments, get & delete them.

Create the necessary endpoints

#### US 2.1 (BONUS) As a user, I want to be able to filter the enrichments by status

A client must also be able to filter the enrichments by its status. 

*The dashboard status filter is greyed out until this field is in the proto.*


### EPIC 3. New provider: `gamma`

#### US 3.0 Provider gets contact's gamertag

`gamma` finds new data: the **gamertag** of the person.
Use gofakeit to make the data.
- Add `gamma` at the end of the waterfall.
- Give `gamma` a pool of **10 credits**.

#### US 3.1 As a user, I want to be able to enrich contact's gamertag

- A client can ask for this new field when it creates an enrichment.
- Return the new data in the gRPC API.
- The dashboard shows `gamertag` greyed out until `FIELD_GAMERTAG` is in the
  proto `Field` enum.

### EPIC 4. Run it

#### US 4.0 Load test

```bash
make load      # creates 100 enrichments, then prints a summary
```

Look at the result. Tell us what you see and what you would do.

### EPIC 5. Open Question

#### US 5.0 Which functional system or workflow would you consider to let the user chose its own waterfall ?
Don't implement it, you can write your solution in `NOTES.md`

## What we look at

- The code is easy to read and follows the existing structure.
- Your explanations: write your notes, choices and questions in a `NOTES.md` file.
