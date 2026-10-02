package nats

import (
	"context"
	"fmt"
	"sampay-bank/constants"
)

func (c *Client) Publish(
	ctx context.Context,
	subject constants.EventType,
	data []byte,
) error {
	_, err := c.js.Publish(ctx, string(subject), data)
	if err != nil {
		return fmt.Errorf("publish to %s: %w", subject, err)
	}

	return nil
}