package nats

import (
	"crypto/ed25519"
	"fmt"

	"sampay-bank/config"
	"sampay-bank/security"
	"sampay-bank/services"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.temporal.io/sdk/client"
)

type Client struct {
	conn           *nats.Conn
	js             jetstream.JetStream
	service        *services.Services
	temporalClient client.Client

	signer   *security.Signer
	verifier *security.Verifier
}

func NewClient(
	config *config.NatsConfig, 
	service *services.Services,
	temporalClient client.Client,
	privateKey ed25519.PrivateKey,
	sampayPublicKey ed25519.PublicKey,
	) (*Client, error) {
	conn, err := nats.Connect(config.URL)
	if err != nil {
		return nil, fmt.Errorf("connect to nats: %w", err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()

		return nil, fmt.Errorf("create jetstream client: %w", err)
	}

	signer, err := security.NewSigner(privateKey)
	if err != nil {
		return nil, fmt.Errorf("create event signer: %w", err)
	}

	verifier, err := security.NewVerifier(sampayPublicKey)
	if err != nil {
		return nil, fmt.Errorf("create event verifier: %w", err)
	}

	return &Client{
		conn: conn,
		js:   js,
		service: service,
		temporalClient: temporalClient,
		signer: signer,
		verifier: verifier,
	}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}