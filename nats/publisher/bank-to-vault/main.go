package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	natsURL = "nats://localhost:4222"

	creditRequestedSubject = "sampay.bank.vault.topup.requested"
)

type CreateBankToVaultRequest struct {
	ReferenceID   uuid.UUID       `json:"reference_id"`
	VaultID      uuid.UUID       `json:"vault_id"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
}

type BankToVaultEvent struct {
	EventID   uuid.UUID                 `json:"event_id"`
	EventType string                    `json:"event_type"`
	Payload   CreateBankToVaultRequest `json:"payload"`
}

func main() {
	ctx := context.Background()

	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("connect to NATS: %v", err)
	}
	defer conn.Close()

	js, err := jetstream.New(conn)
	if err != nil {
		log.Fatalf("create JetStream client: %v", err)
	}

	event := BankToVaultEvent{
		EventID:   uuid.New(),
		EventType: creditRequestedSubject,
		Payload: CreateBankToVaultRequest{
			ReferenceID:   uuid.New(),
			VaultID:      uuid.MustParse("75bfb07d-e77a-47c6-bed1-b1c999efd96e"),
			Amount:        decimal.NewFromInt(1000),
			Currency:      "INR",
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Fatalf("marshal event: %v", err)
	}

	ack, err := js.Publish(
		ctx,
		creditRequestedSubject,
		data,
	)
	if err != nil {
		log.Fatalf("publish event: %v", err)
	}

	log.Printf(
		"bank-to-vault event published: event_id=%s sequence=%d reference_id=%s",
		event.EventID,
		ack.Sequence,
		event.Payload.ReferenceID,
	)
}