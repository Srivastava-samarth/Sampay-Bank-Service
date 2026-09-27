package temporal

import (
	"sampay-bank/config"

	"go.temporal.io/sdk/client"
)

func NewClient(cfg *config.TemporalConfig) (client.Client, error) {
	return client.Dial(client.Options{
		HostPort: cfg.Host,
	})
}
