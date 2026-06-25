package hedera

import (
	"fmt"
	"strings"

	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func unfreezeAccount(client *hiero.Client, accountID hiero.AccountID, tokenID hiero.TokenID) error {
	resp, err := hiero.NewTokenUnfreezeTransaction().
		SetAccountID(accountID).
		SetTokenID(tokenID).
		Execute(client)
	if err != nil {
		return err
	}
	_, err = resp.SetValidateStatus(true).GetReceipt(client)
	return err
}

func tokenBalance(client *hiero.Client, accountID hiero.AccountID, tokenID hiero.TokenID) (uint64, error) {
	balance, err := hiero.NewAccountBalanceQuery().
		SetAccountID(accountID).
		Execute(client)
	if err != nil {
		return 0, err
	}
	return balance.Tokens.Get(tokenID), nil
}

func InvestorTokenBalance(client *hiero.Client, investorID hiero.AccountID, tokenID hiero.TokenID) (uint64, error) {
	return tokenBalance(client, investorID, tokenID)
}

func treasuryTokenBalance(client *hiero.Client, treasuryID hiero.AccountID, tokenID hiero.TokenID) (uint64, error) {
	return tokenBalance(client, treasuryID, tokenID)
}

func AssociateToken(client *hiero.Client, investorID hiero.AccountID, investorKey hiero.PrivateKey, tokenID hiero.TokenID) error {
	txResp, err := hiero.NewTokenAssociateTransaction().
		SetAccountID(investorID).
		AddTokenID(tokenID).
		FreezeWith(client)
	if err != nil {
		return fmt.Errorf("associate freeze: %w", err)
	}

	txResp.Sign(investorKey)

	receipt, err := txResp.Execute(client)
	if err != nil {
		return fmt.Errorf("associate execute: %w", err)
	}

	_, err = receipt.SetValidateStatus(true).GetReceipt(client)
	if err != nil {
		if strings.Contains(err.Error(), "TOKEN_ALREADY_ASSOCIATED_TO_ACCOUNT") {
			fmt.Printf("✓ Investor %s already associated token %s\n", investorID, tokenID)
			return nil
		}
		return fmt.Errorf("associate receipt: %w", err)
	}

	fmt.Printf("✓ Investor %s associated token %s\n", investorID, tokenID)
	return nil
}
