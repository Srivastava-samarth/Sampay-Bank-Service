package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sampay-bank/security"

	"github.com/nats-io/nats.go/jetstream"
)

const BankingCommandsConsumer = "BANKING_COMMANDS"

func (c *Client) CreateBankingCommandsConsumer(
	ctx context.Context,
) (jetstream.Consumer, error) {
	consumer, err := c.js.CreateOrUpdateConsumer(
		ctx,
		BankingEventsStream,
		jetstream.ConsumerConfig{
			Durable:       BankingCommandsConsumer,
			FilterSubject: "sampay.bank.>",
			AckPolicy:     jetstream.AckExplicitPolicy,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create banking commands consumer: %w",
			err,
		)
	}

	return consumer, nil
}

func (c *Client) ConsumeBankingCommands(
	ctx context.Context,
	consumer jetstream.Consumer,
) (jetstream.ConsumeContext, error) {
	consumeContext, err := consumer.Consume(
		func(msg jetstream.Msg) {
			var event security.SignedEvent

			if err := json.Unmarshal(msg.Data(), &event); err != nil {
				log.Printf("unmarshal banking event: %v", err)
				return
			}

			if err := c.verifier.VerifyEvent(event); err != nil {
				log.Printf(
					"invalid event signature subject=%s: %v",
					msg.Subject(),
					err,
				)
				return
			}
			if err := c.handleBankingEvents(ctx, msg); err != nil {
				log.Printf("handle banking event: %v", err)
				return
			}

			if err := msg.Ack(); err != nil {
				log.Printf("ack message: %v", err)
			}
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"consume banking commands: %w",
			err,
		)
	}

	return consumeContext, nil
}

func (c *Client) handleBankingEvents(
	ctx context.Context,
	msg jetstream.Msg,
) error {
	log.Printf(
		"received banking event subject=%s data=%s",
		msg.Subject(),
		string(msg.Data()),
	)

	switch msg.Subject() {
	case "sampay.bank.account.create.requested":
		return c.handleCreateBankAccount(ctx, msg)
	case "sampay.bank.transfer.requested":
		return c.handleBankToBankTransfer(ctx, msg)
	case "sampay.bank.wallet.bank.credit.requested":
		return c.handleBankCredit(ctx, msg)
	case "sampay.bank.wallet.bank.debit.requested":
		return c.handleBankDebit(ctx, msg)
	case "sampay.bank.vault.topup.requested":
		return c.handleVaultTopup(ctx, msg)

	default:
		return fmt.Errorf(
			"unsupported banking event subject: %s",
			msg.Subject(),
		)
	}
}
