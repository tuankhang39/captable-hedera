package hedera

import (
	"fmt"
	"os"

	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func VaultContractIDFromEnv() (hiero.AccountID, error) {
	idStr := os.Getenv("VESTING_CONTRACT_ID")
	if idStr == "" {
		return hiero.AccountID{}, fmt.Errorf("VESTING_CONTRACT_ID is not set")
	}
	return hiero.AccountIDFromString(idStr)
}

// TransferToVault mint (nếu thiếu) rồi chuyển BPS từ treasury → vault contract.
func TransferToVault(client *hiero.Client, treasuryKey hiero.PrivateKey, treasuryID, vaultID hiero.AccountID, tokenID hiero.TokenID, amount int64) error {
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
	}

	if err := unfreezeAccount(client, treasuryID, tokenID); err != nil {
		return fmt.Errorf("unfreeze treasury: %w", err)
	}
	if err := unfreezeAccount(client, vaultID, tokenID); err != nil {
		return fmt.Errorf("unfreeze vault before transfer: %w", err)
	}

	transferResp, err := hiero.NewTransferTransaction().
		AddTokenTransfer(tokenID, treasuryID, -amount).
		AddTokenTransfer(tokenID, vaultID, amount).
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

	// FreezeDefault=true → vault bị freeze sau khi nhận token, phải unfreeze để claim() chuyển được
	if err := unfreezeAccount(client, vaultID, tokenID); err != nil {
		return fmt.Errorf("unfreeze vault: %w", err)
	}

	fmt.Printf("✓ Transfer %d BPS → Vault %s\n", amount, vaultID)
	return nil
}

// ClaimFromVault gọi claim() trên VestingVault — investor ký transaction.
func ClaimFromVault(client *hiero.Client, investorID hiero.AccountID, investorKey hiero.PrivateKey, contractID hiero.ContractID) error {
	tx, err := hiero.NewContractExecuteTransaction().
		SetContractID(contractID).
		SetGas(500_000).
		SetFunction("claim", nil).
		FreezeWith(client)
	if err != nil {
		return fmt.Errorf("claim freeze: %w", err)
	}

	tx.Sign(investorKey)

	resp, err := tx.Execute(client)
	if err != nil {
		return fmt.Errorf("claim execute: %w", err)
	}
	_, err = resp.SetValidateStatus(true).GetReceipt(client)
	if err != nil {
		return fmt.Errorf("claim receipt: %w", err)
	}

	fmt.Printf("✓ Investor %s claim từ vault %s\n", investorID, contractID)
	return nil
}

func VaultHieroContractIDFromEnv() (hiero.ContractID, error) {
	idStr := os.Getenv("VESTING_CONTRACT_ID")
	if idStr == "" {
		return hiero.ContractID{}, fmt.Errorf("VESTING_CONTRACT_ID is not set")
	}
	return hiero.ContractIDFromString(idStr)
}
