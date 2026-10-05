# SamPay Banking Service

A standalone banking backend service built as part of **SamPay**, a fintech learning project.

The service is responsible for bank-side operations such as bank accounts, transfers, vaults, and banking ledger management. It communicates with SamPay asynchronously using **NATS JetStream** and uses **Temporal** for reliable workflow orchestration.

---

## Tech Stack

* **Go**
* **Gin**
* **GORM**
* **PostgreSQL**
* **NATS JetStream**
* **Temporal**
* **Docker**

---

## Architecture

```text
                    ┌───────────────┐
                    │    SamPay     │
                    │               │
                    │ Wallets       │
                    │ Payments      │
                    │ Merchants     │
                    │ Payouts       │
                    └───────┬───────┘
                            │
                       NATS JetStream
                            │
                            ▼
                    ┌───────────────┐
                    │   Banking     │
                    │   Service     │
                    │               │
                    │ Bank Accounts │
                    │ Transfers     │
                    │ Vaults        │
                    │ Ledger        │
                    │ Events        │
                    └───────┬───────┘
                            │
                            ▼
                       PostgreSQL
```

### Service Boundaries

**SamPay owns**

* Merchants
* Wallets
* Payments
* Payouts
* Refunds
* Settlements

**Banking Service owns**

* Bank accounts
* Bank transfers
* Bank-side debit/credit operations
* Vaults
* Banking ledger
* Banking events

The services do not directly access each other's databases.

---

## Features

* Bank account creation
* Bank-to-bank transfers
* Wallet-to-bank transfers
* Bank-to-wallet transfers
* Bank-to-vault transfers
* Double-entry-style banking ledger
* Event-based service communication
* Event idempotency
* HTTP idempotency
* Temporal workflows
* PostgreSQL transactions
* Row-level locking for concurrent balance updates
* NATS JetStream durable messaging
* Retry and failure handling

---

## Event Flow

Banking commands from SamPay are published to NATS:

```text
sampay.bank.account.create.requested
sampay.bank.debit.requested
sampay.bank.credit.requested
sampay.bank.transfer.requested
```

The Banking Service processes these commands and publishes the result:

```text
bank.sampay.account.created
bank.sampay.account.create.failed

bank.sampay.debit.completed
bank.sampay.debit.failed

bank.sampay.credit.completed
bank.sampay.credit.failed

bank.sampay.transfer.completed
bank.sampay.transfer.failed
```

Duplicate requests can result in a duplicate response event:

```text
bank.sampay.account.create.duplicate
```

---

## Event Idempotency

Every incoming event contains a unique `event_id`.

Events are persisted before processing:

```text
pending
   │
   ▼
processing
   │
   ├───────────────┐
   ▼               ▼
processed        failed
```

Duplicate events are detected using `event_id`.

```text
Incoming Event
      │
      ▼
   event_id
      │
      ├── New
      │    └── Process
      │
      └── Existing
           ├── pending    → retry
           ├── processing → ignore
           ├── processed  → duplicate response
           └── failed     → duplicate response
```

This prevents the same banking operation from being executed multiple times.

---

## Transfers

Bank-to-bank transfers are executed inside a single PostgreSQL transaction.

```text
Create Transfer
      │
      ▼
Temporal Workflow
      │
      ▼
Lock Sender
      │
      ▼
Lock Receiver
      │
      ▼
Validate Balance
      │
      ▼
Debit Sender
      │
      ▼
Credit Receiver
      │
      ▼
Create Ledger Entries
      │
      ▼
Complete Transfer
      │
      ▼
Publish Completion Event
```

Row-level locking is used to protect balances during concurrent transfers.

---

## Project Structure

```text
.
├── config/
├── controllers/
├── dto/
├── models/
├── repository/
│   ├── bank_account.go
│   ├── transfer.go
│   ├── ledger_transaction.go
│   ├── ledger_entry.go
│   ├── event.go
│   └── idempotency_key.go
├── services/
├── activities/
├── workflows/
├── nats/
│   ├── nats.go
│   ├── stream.go
│   ├── publisher.go
│   └── consumer.go
├── migrations/
├── .env.example
├── main.go
└── README.md
```

---

## Getting Started

### Prerequisites

Make sure you have:

* Go
* Docker
* PostgreSQL
* NATS with JetStream
* Temporal

### Clone

```bash
git clone <repository-url>
cd bank-service
```

### Environment

Create your environment file:

```bash
cp .env.example .env
```

Configure:

```env
DATABASE_URL=...
NATS_URL=nats://localhost:4222
TEMPORAL_HOST=localhost:7234
```

### Run the service

```bash
go run .
```

---

## Testing

The project includes tests for:

* Banking business logic
* Database operations
* Event processing
* Idempotency
* Concurrent transfers
* Temporal workflows

Additional real-world failure scenarios are tested against running infrastructure, including:

* Duplicate events
* Temporal unavailable
* NATS redelivery
* Failed workflows
* Insufficient balance
* Concurrent transfers

---

## Design Principles

* **Clear service ownership**
* **Transactional state changes**
* **Idempotent event processing**
* **Durable workflow execution**
* **Explicit event contracts**
* **Database-level concurrency control**
* **No cross-service database access**

---

## Status

🚧 **In Development**

Core banking workflows are implemented and the service is currently being hardened through failure, retry, idempotency, and concurrency testing.

---

## Related Project

**SamPay** — the main fintech backend that integrates with the Banking Service.
