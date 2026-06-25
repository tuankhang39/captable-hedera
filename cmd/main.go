package main

import (
	"log"
	"strings"

	"github.com/joho/godotenv"
	"github.com/tuankhang39/captable-hedera/internal/hedera"
)

const mintAmount = 100_000 // BPS allocation per investor into vault

func main() {
	godotenv.Load()

	client, err := hedera.NewTestnetClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// --- Treasury ---
	treasuryID, treasuryKey, err := hedera.OperatorFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	tokenID, err := hedera.TokenIDFromEnv()
	if err != nil {
		log.Fatal("HEDERA_TOKEN_ID required") // do not auto-create on every run in production
	}

	vaultID, err := hedera.VaultContractIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if err := hedera.TransferToVault(client, treasuryKey, treasuryID, vaultID, tokenID, mintAmount); err != nil {
		log.Fatal(err)
	}
	// createSchedule: npm run create:schedule (admin, once per investor — before first claim)

	// --- Investor ---
	investorID, investorKey, err := hedera.InvestorFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if err := hedera.AssociateToken(client, investorID, investorKey, tokenID); err != nil {
		log.Fatal(err)
	}

	contractID, err := hedera.VaultHieroContractIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if err := hedera.ClaimFromVault(client, investorID, investorKey, contractID); err != nil {
		if strings.Contains(err.Error(), "CONTRACT_REVERT_EXECUTED") {
			log.Println("Nothing to claim (claimable = 0)")
		} else {
			log.Fatal(err)
		}
	}

	balance, err := hedera.InvestorTokenBalance(client, investorID, tokenID)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Investor balance BPS: %d", balance)
}
