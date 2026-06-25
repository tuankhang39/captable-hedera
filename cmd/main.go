package main

import (
	"log"
	"strings"

	"github.com/joho/godotenv"
	"github.com/tuankhang39/captable-hedera/internal/hedera"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file")
	}

	client, err := hedera.NewTestnetClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	tokenID, err := hedera.TokenIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Token: %s", tokenID)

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
			log.Println("Không có token để claim (claimable = 0)")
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
