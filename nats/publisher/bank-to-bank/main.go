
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
	natsURL       = "nats://localhost:4222"
	transferSubject = "sampay.bank.transfer.requested"
)

type TransferRequest struct {
	ReferenceID       string `json:"reference_id"`
	SenderAccountID   string `json:"sender_account_id"`
	ReceiverAccountID string `json:"receiver_account_id"`
	Amount            int    `json:"amount"`
	Currency          string `json:"currency"`
}

type TransferEvent struct {
	EventID   uuid.UUID       `json:"event_id"`
	EventType string          `json:"event_type"`
	Payload   TransferRequest `json:"payload"`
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

	event := TransferEvent{
		EventID:   uuid.New(),
		EventType: transferSubject,
		Payload: TransferRequest{
			ReferenceID:       uuid.NewString(),
			SenderAccountID:   "c7966683-ea6e-400b-92f5-bb9a005d3315",
			ReceiverAccountID: "fc28dbb5-1ccc-4c0a-b349-6976079c0f64",
			Amount:            1000,
			Currency:          "INR",
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Fatalf("marshal transfer event: %v", err)
	}

	ack, err := js.Publish(ctx, transferSubject, data)
	if err != nil {
		log.Fatalf("publish transfer event: %v", err)
	}

	log.Printf(
		"event published: event_id=%s sequence=%d",
		event.EventID,
		ack.Sequence,
	)
}