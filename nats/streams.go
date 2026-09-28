package nats

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
)

const BankingEventsStream = "BANKING_EVENTS"

func (c *Client) CreateBankingEventsStream(
	ctx context.Context,
) (jetstream.Stream, error) {
	stream, err := c.js.CreateOrUpdateStream(
		ctx,
		jetstream.StreamConfig{
			Name: BankingEventsStream,
			Subjects: []string{
				"sampay.bank.>",
				"bank.sampay.>",
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create banking events stream: %w", err)
	}

	return stream, nil
}