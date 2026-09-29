package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func GenerateUUID() uuid.UUID {
	return uuid.New()
}

func GenerateLedgerReference() string {
	id := uuid.New()
	return "ldg_" + hex.EncodeToString(id[:])[:12]
}

func GenerateBankAccountNumber() string {
	min := big.NewInt(1_000_000_000_000)
	max := big.NewInt(9_999_999_999_999)

	rangeSize := new(big.Int).Sub(max, min)
	rangeSize.Add(rangeSize, big.NewInt(1))

	n, err := rand.Int(rand.Reader, rangeSize)
	if err != nil {
		panic("failed to generate bank account number")
	}

	n.Add(n, min)

	return n.String()
}

func CalculateFees(
	amount decimal.Decimal,
	) (decimal.Decimal, error) {
	if amount.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("amount must be greater than 0")
	}

	feeRate := decimal.NewFromInt(1).Div(decimal.NewFromInt(100))
	fee := amount.Mul(feeRate)

	return fee, nil
}
