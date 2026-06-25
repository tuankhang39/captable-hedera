package hedera

import (
	"fmt"
	"os"

	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func OperatorFromEnv() (hiero.AccountID, hiero.PrivateKey, error) {
	operatorID, err := hiero.AccountIDFromString(os.Getenv("HEDERA_ACCOUNT_ID"))
	if err != nil {
		return hiero.AccountID{}, hiero.PrivateKey{}, fmt.Errorf("invalid account id: %w", err)
	}

	operatorKey, err := hiero.PrivateKeyFromString(os.Getenv("HEDERA_PRIVATE_KEY"))
	if err != nil {
		return hiero.AccountID{}, hiero.PrivateKey{}, fmt.Errorf("invalid private key: %w", err)
	}

	return operatorID, operatorKey, nil
}

func InvestorFromEnv() (hiero.AccountID, hiero.PrivateKey, error) {
	investorID, err := hiero.AccountIDFromString(os.Getenv("INVESTOR_ACCOUNT_ID"))
	if err != nil {
		return hiero.AccountID{}, hiero.PrivateKey{}, fmt.Errorf("invalid investor account id: %w", err)
	}

	investorKey, err := hiero.PrivateKeyFromString(os.Getenv("INVESTOR_PRIVATE_KEY"))
	if err != nil {
		return hiero.AccountID{}, hiero.PrivateKey{}, fmt.Errorf("invalid investor private key: %w", err)
	}

	return investorID, investorKey, nil
}

func TokenIDFromEnv() (hiero.TokenID, error) {
	tokenIDStr := os.Getenv("HEDERA_TOKEN_ID")
	if tokenIDStr == "" {
		return hiero.TokenID{}, fmt.Errorf("HEDERA_TOKEN_ID is not set")
	}

	tokenID, err := hiero.TokenIDFromString(tokenIDStr)
	if err != nil {
		return hiero.TokenID{}, fmt.Errorf("invalid token id: %w", err)
	}

	return tokenID, nil
}

func NewTestnetClient() (*hiero.Client, error) {
	operatorID, operatorKey, err := OperatorFromEnv()
	if err != nil {
		return nil, err
	}

	client := hiero.ClientForTestnet()
	client.SetOperator(operatorID, operatorKey)
	return client, nil
}
