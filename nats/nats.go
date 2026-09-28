package nats

import (
	"fmt"

	"sampay-bank/config"
	"sampay-bank/services"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.temporal.io/sdk/client"
)

type Client struct {
	conn *nats.Conn
	js   jetstream.JetStream
	service *services.Services
	temporalClient client.Client
}

func NewClient(
	config *config.NatsConfig, 
	service *services.Services,
	temporalClient client.Client,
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

	return &Client{
		conn: conn,
		js:   js,
		service: service,
		temporalClient: temporalClient,
	}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}