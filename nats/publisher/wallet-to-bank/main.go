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

	creditRequestedSubject = "sampay.bank.wallet.bank.credit.requested"
)

type CreateWalletToBankRequest struct {
	ReferenceID   uuid.UUID       `json:"reference_id"`
	WalletID      uuid.UUID       `json:"wallet_id"`
	BankAccountID uuid.UUID       `json:"bank_account_id"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
}

type WalletToBankEvent struct {
	EventID   uuid.UUID                 `json:"event_id"`
	EventType string                    `json:"event_type"`
	Payload   CreateWalletToBankRequest `json:"payload"`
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

	event := WalletToBankEvent{
		EventID:   uuid.New(),
		EventType: creditRequestedSubject,
		Payload: CreateWalletToBankRequest{
			ReferenceID:   uuid.New(),
			WalletID:      uuid.MustParse("901452d3-3563-4f69-858c-82464247ae96"),
			BankAccountID: uuid.MustParse("fc28dbb5-1ccc-4c0a-b349-6976079c0f64"),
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
		"wallet-to-bank event published: event_id=%s sequence=%d reference_id=%s",
		event.EventID,
		ack.Sequence,
		event.Payload.ReferenceID,
	)
}