package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"

	"sampay-bank/security"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	natsURL = "nats://localhost:4222"

	bankAccountCreateRequested = "sampay.bank.account.create.requested"

	// Test-only SamPay private key.
	sampayPrivateKey = "YeeCJuP97aIEOTtr3xr+Pf34DqEeKGHG0e6FlJW4CdueM7is6S057Mgyaac2SUq27UmNliJ3yx7KOrNMwxKIag=="

	// Corresponding public key:
	// WYzTURnjB2RuflmEA8s1485qIzIg27i47kwA7r8I7ps=
)

type CreateBankAccountRequest struct {
	AccountType string `json:"account_type"`
	AccountName string `json:"account_name"`
}

func main() {
	ctx := context.Background()

	// Load SamPay private key.
	privateKeyBytes, err := base64.StdEncoding.DecodeString(
		sampayPrivateKey,
	)
	if err != nil {
		log.Fatalf("decode private key: %v", err)
	}

	signer, err := security.NewSigner(privateKeyBytes)
	if err != nil {
		log.Fatalf("create signer: %v", err)
	}

	// Create event payload.
	payload, err := json.Marshal(CreateBankAccountRequest{
		AccountType: "primary",
		AccountName: "Test Merchant 5",
	})
	if err != nil {
		log.Fatalf("marshal payload: %v", err)
	}

	event := security.EventEnvelope{
		EventID:   uuid.New(),
		EventType: bankAccountCreateRequested,
		Payload:   payload,
	}

	// Sign event.
	signedEvent, err := signer.SignEvent(event)
	if err != nil {
		log.Fatalf("sign event: %v", err)
	}

	// Marshal signed event.
	data, err := json.Marshal(signedEvent)
	if err != nil {
		log.Fatalf("marshal signed event: %v", err)
	}

	// Connect to NATS.
	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("connect to nats: %v", err)
	}
	defer conn.Close()

	js, err := jetstream.New(conn)
	if err != nil {
		log.Fatalf("create jetstream client: %v", err)
	}

	// Publish signed event.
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