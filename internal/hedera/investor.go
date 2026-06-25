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

// UnfreezeInvestor unlocks the investor account for this token (requires treasury freeze key via client operator).
func UnfreezeInvestor(client *hiero.Client, investorID hiero.AccountID, tokenID hiero.TokenID) error {
	if err := unfreezeAccount(client, investorID, tokenID); err != nil {
		return fmt.Errorf("unfreeze investor: %w", err)
	}
	fmt.Printf("✓ Investor %s unfrozen for token %s\n", investorID, tokenID)
	return nil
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
			fmt.Printf("✓ Investor %s đã associate token %s (từ trước)\n", investorID, tokenID)
			return nil
		}
		return fmt.Errorf("associate receipt: %w", err)
	}

	fmt.Printf("✓ Investor %s đã associate token %s\n", investorID, tokenID)
	return nil
}

func MintAndTransfer(client *hiero.Client, treasuryKey hiero.PrivateKey, treasuryID hiero.AccountID, investorID hiero.AccountID, tokenID hiero.TokenID, amount int64) error {
	available, err := treasuryTokenBalance(client, treasuryID, tokenID)
	if err != nil {
		return fmt.Errorf("treasury balance: %w", err)
	}

	if available < uint64(amount) {
		need := uint64(amount) - available
		mintResp, err := hiero.NewTokenMintTransaction().
			SetTokenID(tokenID).
			SetAmount(need).
			Execute(client)
		if err != nil {
			return fmt.Errorf("mint: %w", err)
		}
		_, err = mintResp.SetValidateStatus(true).GetReceipt(client)
		if err != nil {
			return fmt.Errorf("mint receipt: %w", err)
		}
		fmt.Printf("✓ Mint %d token vào Treasury\n", need)
	} else {
		fmt.Printf("✓ Treasury đã có %d token, bỏ qua mint\n", available)
	}

	// FreezeDefault=true → account bị freeze khi associate/mint, phải unfreeze trước khi transfer
	if err := unfreezeAccount(client, treasuryID, tokenID); err != nil {
		return fmt.Errorf("unfreeze treasury: %w", err)
	}
	fmt.Printf("✓ Unfreeze Treasury %s\n", treasuryID)

	if err := unfreezeAccount(client, investorID, tokenID); err != nil {
		return fmt.Errorf("unfreeze investor: %w", err)
	}
	fmt.Printf("✓ Unfreeze Investor %s\n", investorID)

	transferResp, err := hiero.NewTransferTransaction().
		AddTokenTransfer(tokenID, treasuryID, -amount).
		AddTokenTransfer(tokenID, investorID, amount).
		FreezeWith(client)
	if err != nil {
		return fmt.Errorf("transfer freeze: %w", err)
	}

	transferResp.Sign(treasuryKey)

	resp, err := transferResp.Execute(client)
	if err != nil {
		return fmt.Errorf("transfer execute: %w", err)
	}
	_, err = resp.SetValidateStatus(true).GetReceipt(client)
	if err != nil {
		return fmt.Errorf("transfer receipt: %w", err)
	}

	// Khóa investor sau khi nhận token (vesting — không chuyển tiếp được)
	freezeResp, err := hiero.NewTokenFreezeTransaction().
		SetAccountID(investorID).
		SetTokenID(tokenID).
		Execute(client)
	if err != nil {
		return fmt.Errorf("freeze investor: %w", err)
	}
	_, err = freezeResp.SetValidateStatus(true).GetReceipt(client)
	if err != nil {
		return fmt.Errorf("freeze investor receipt: %w", err)
	}

	fmt.Printf("✓ Transfer %d token → Investor %s (đã freeze — vesting)\n", amount, investorID)
	return nil
}
