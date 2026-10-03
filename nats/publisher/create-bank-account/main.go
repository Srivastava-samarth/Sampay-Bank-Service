package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	natsURL = "nats://localhost:4222"

	bankAccountCreateRequested = "sampay.bank.account.create.requested"
)

type CreateBankAccountEvent struct {
	EventID   uuid.UUID                `json:"event_id"`
	EventType string                   `json:"event_type"`
	Payload   CreateBankAccountRequest `json:"payload"`
}

type CreateBankAccountRequest struct {
	AccountType   string `json:"account_type"`
	AccountName string `json:"account_name"`
}

func main() {
	ctx := context.Background()

	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("connect to nats: %v", err)
	}
	defer conn.Close()

	js, err := jetstream.New(conn)
	if err != nil {
		log.Fatalf("create jetstream client: %v", err)
	}

	event := CreateBankAccountEvent{
		EventID: uuid.MustParse("f3e345e6-0cfe-4c03-b430-8afeebbb8707"),
		EventType: bankAccountCreateRequested,
		Payload: CreateBankAccountRequest{
			AccountType:   "primary",
			AccountName: "Test Merchant 5",
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Fatalf("marshal event: %v", err)
	}

	ack, err := js.Publish(
		ctx,
		bankAccountCreateRequested,
		data,
	)
	if err != nil {
		log.Fatalf("publish event: %v", err)
	}

	log.Printf(
		"event published: event_id=%s sequence=%d",
		event.EventID,
		ack.Sequence,
	)
}