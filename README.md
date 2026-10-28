
# SamPay Banking Service

A standalone banking backend built in Go as part of the SamPay fintech platform.

The Banking Service manages bank accounts, transfers, vaults, and banking ledger operations. It communicates asynchronously with the Payment Service through NATS JetStream and uses Temporal for workflow orchestration.

## Architecture

SamPay and the Banking Service operate as independent services, each owning its data and business logic.

```text
                 ┌───────────────────────────┐
                 │       Payment Service     │
                 │                           │
                 │  Merchants & Wallets      │
                 │  Payments & Refunds       │
                 │  Payouts & Settlements    │
                 │  Temporal Workflows       │
                 └─────────────┬─────────────┘
                               │
                     NATS JetStream
                    Commands & Events
                               │
                               ▼
                 ┌───────────────────────────┐
                 │      Banking Service      │
                 │                           │
                 │  Bank Accounts            │
                 │  Transfer Processing      │
                 │  Vault Operations         │
                 │  Banking Ledger           │
                 │  Event Processing         │
                 └─────────────┬─────────────┘
                               │
                               ▼
                       ┌──────────────┐
                       │  PostgreSQL  │
                       └──────────────┘
```

### Service Boundaries

**Payment Service owns:**
- Merchants
- Wallets
- Payments and refunds
- Payouts and settlements
- Payment orchestration

**Banking Service owns:**
- Bank accounts
- Bank transfers
- Bank-side debit and credit operations
- Vaults
- Banking ledger
- Banking events

Each service owns its database. Cross-service communication happens through NATS messages rather than direct database access.

### Communication Flow

1. The Payment Service publishes a banking command to NATS JetStream.
2. The Banking Service consumes and processes the command.
3. The Banking Service persists the resulting state and publishes a result event.
4. The Payment Service consumes the event and continues its business workflow.

Temporal orchestrates long-running workflows, while PostgreSQL transactions protect related banking state changes.

## Tech Stack

- Go
- Gin
- GORM
- PostgreSQL
- NATS JetStream
- Temporal
- Docker

## Features

### Banking Operations

- Bank account creation
- Bank-to-bank transfers
- Wallet-to-bank transfers
- Bank-to-wallet transfers
- Bank-to-vault transfers
- Banking ledger management

### Reliability and Consistency

- PostgreSQL transactions
- Row-level locking for concurrent balance updates
- Event idempotency using unique event identifiers
- HTTP idempotency
- Durable NATS JetStream messaging
- Temporal workflow orchestration
- Retry and failure handling
- Explicit success and failure events

## NATS JetStream Integration

The Banking Service uses NATS JetStream for asynchronous communication with the Payment Service.

### Incoming Commands

| Subject | Purpose |
|---|---|
| `sampay.bank.account.create.requested` | Request bank account creation |
| `sampay.bank.debit.requested` | Request a debit operation |
| `sampay.bank.credit.requested` | Request a credit operation |
| `sampay.bank.transfer.requested` | Request a bank transfer |

### Outgoing Events

| Subject | Purpose |
|---|---|
| `bank.sampay.account.created` | Account created |
| `bank.sampay.account.create.failed` | Account creation failed |
| `bank.sampay.debit.completed` | Debit completed |
| `bank.sampay.debit.failed` | Debit failed |
| `bank.sampay.credit.completed` | Credit completed |
| `bank.sampay.credit.failed` | Credit failed |
| `bank.sampay.transfer.completed` | Transfer completed |
| `bank.sampay.transfer.failed` | Transfer failed |
| `bank.sampay.account.create.duplicate` | Duplicate account request detected |

JetStream provides durable messaging and redelivery. Application-level idempotency prevents repeated delivery from unintentionally repeating banking operations.

## Event Idempotency

Incoming events contain a unique `event_id`. The Banking Service persists event-processing state to track execution and detect duplicate deliveries.

```text
Incoming Event
      |
      v
 Check event_id
      |
      +---- New Event ------> Process
      |                         |
      |                         v
      |                    Persist Result
      |
      +---- Existing Event --> Check State
                                  |
                     +------------+------------+
                     |            |            |
                  Pending     Processing    Processed
                     |            |            |
                   Retry        Ignore     Duplicate
                                            Response
```

The event lifecycle includes:

- `pending`
- `processing`
- `processed`
- `failed`

Duplicate handling depends on the persisted state, helping prevent completed operations from executing again when messages are redelivered.

## Transfer Processing

Bank-to-bank transfers use a PostgreSQL transaction to maintain consistency between account balances and ledger entries.

```text
Transfer Request
       |
       v
Temporal Workflow
       |
       v
Lock Sender Account
       |
       v
Lock Receiver Account
       |
       v
Validate Balance
       |
       v
Debit Sender
       |
       v
Credit Receiver
       |
       v
Create Ledger Entries
       |
       v
Commit Transaction
       |
       v
Publish Result Event
```

Row-level locking protects balances during concurrent transfers. Related database changes are committed together or rolled back together.

## Getting Started

### Prerequisites

- Go
- Docker
- PostgreSQL
- NATS with JetStream enabled
- Temporal Server

Ensure the required services are running and accessible before starting the Banking Service.

### Clone the Repository

```bash
git clone <repository-url>
cd bank-service
```

Replace `<repository-url>` with the actual repository URL.

### Configure Environment Variables

Create a local environment file:

```bash
cp .env.example .env
```

Configure the required connection settings. For example:

```env
DATABASE_URL=...
NATS_URL=nats://localhost:4222
TEMPORAL_HOST=localhost:7234
```

Use the exact variable names and connection settings expected by the application.

### Run the Service

```bash
go run .
```

## Testing

The test suite covers banking logic and reliability-sensitive behavior, including:

- Banking business logic
- Database operations
- Event processing and idempotency
- Concurrent transfers
- Temporal workflows
- Insufficient-balance scenarios
- NATS redelivery
- Workflow failures and retry behavior

Run the Go tests:

```bash
go test ./...
```

Tests that depend on PostgreSQL, NATS JetStream, or Temporal require the corresponding infrastructure to be running and correctly configured.

## Design Principles

- **Clear service ownership:** Each service controls its own data and business rules.
- **Transactional consistency:** Related banking state changes are committed atomically.
- **Concurrency safety:** Database-level locking protects balance updates.
- **Idempotent processing:** Duplicate messages must not repeat completed banking operations.
- **Durable messaging:** JetStream supports persistent delivery and redelivery.
- **Workflow orchestration:** Temporal manages long-running business processes.
- **Explicit contracts:** Commands and result events define communication between services.
- **Failure handling:** Retries and failure outcomes are part of the system design.

## Project Status

**Core banking workflows implemented; reliability testing and hardening ongoing.**

The service supports bank account creation, banking transfers, ledger operations, and asynchronous integration with SamPay. Testing focuses on duplicate delivery, concurrent requests, and workflow or infrastructure failures.

## Related Project

**SamPay** — the main fintech backend responsible for payment APIs, merchants, wallets, refunds, payouts, and coordination with the Banking Service.
