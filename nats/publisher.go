package nats

import (
	"context"
	"fmt"
)

func (c *Client) Publish(
	ctx context.Context,
	subject string,
	data []byte,
) error {
	_, err := c.js.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("publish to %s: %w", subject, err)
	}

	return nil
}