package hedera

import (
	"fmt"

	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func CreateVestingToken(client *hiero.Client, treasuryKey hiero.PrivateKey, treasuryID hiero.AccountID) (hiero.TokenID, error) {
	txResp, err := hiero.NewTokenCreateTransaction().
		SetTokenName("Project SAFE+T").
		SetTokenSymbol("BPS").
		SetDecimals(0).
		SetInitialSupply(0).
		SetTreasuryAccountID(treasuryID).
		SetAdminKey(treasuryKey.PublicKey()).
		SetSupplyKey(treasuryKey.PublicKey()).
		SetFreezeKey(treasuryKey.PublicKey()).
		SetFreezeDefault(true).
		Execute(client)
	if err != nil {
		return hiero.TokenID{}, fmt.Errorf("create token: %w", err)
	}

	receipt, err := txResp.SetValidateStatus(true).GetReceipt(client)
	if err != nil {
		return hiero.TokenID{}, err
	}
	if receipt.TokenID == nil {
		return hiero.TokenID{}, fmt.Errorf("create token: no token id in receipt")
	}

	fmt.Printf("Token ID: %s\n", receipt.TokenID)
	return *receipt.TokenID, nil
}
