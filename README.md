# captable-hedera

Project cap table vesting on **Hedera Testnet** — HTS token (BPS) + `VestingVault` smart contract for partial unlock.

## Architecture

```
Treasury mints BPS (HTS, FreezeDefault=true)
        ↓
Transfer BPS → VestingVault contract (Go, idempotent)
        ↓
Admin createSchedule(investor, cliff, duration) (Hardhat)
        ↓
Investor associate + claim() → receives vested tokens only (Go or Hardhat)
```

## Prerequisites

- Go 1.21+
- Node.js 20+
- Hedera Testnet accounts (treasury + investor)
- HBAR testnet on treasury and investor accounts

## Setup

```bash
cp .env.example .env
# Fill in keys — see .env.example
npm install
npm run build
```

## Full flow (order)

```bash
npm run build
npm run deploy:vesting       # 1. Deploy vault (once)
go run ./cmd                 # 2. Fund vault + associate + claim (idempotent fund)
npm run create:schedule      # 3. Admin creates schedule (once per investor)
# later claims:
go run ./cmd                 # or npm run claim
```

**Note:** Run `createSchedule` **before** the investor's first claim. `TransferToVault` skips if the vault already holds >= 100k BPS.

## Environment

| Variable                   | Used by | Description                           |
| -------------------------- | ------- | ------------------------------------- |
| `HEDERA_ACCOUNT_ID`        | Go      | Treasury / operator                   |
| `HEDERA_PRIVATE_KEY`       | Go      | Treasury key (DER `302e...`)          |
| `HEDERA_TOKEN_ID`          | Go      | BPS token ID                          |
| `INVESTOR_ACCOUNT_ID`      | Go      | Investor Hedera ID                    |
| `INVESTOR_PRIVATE_KEY`     | Go      | Investor key (DER)                    |
| `VESTING_CONTRACT_ID`      | Go      | Vault contract `0.0.xxxxx`            |
| `VESTING_CONTRACT_EVM`     | Hardhat | Vault EVM address                     |
| `EVM_PRIVATE_KEY`          | Hardhat | Treasury ECDSA (`0x` + 64 hex)        |
| `EVM_INVESTOR_PRIVATE_KEY` | Hardhat | Investor ECDSA for `claim.ts`         |
| `INVESTOR_EVM_ADDRESS`     | Hardhat | Investor `0x...` for `createSchedule` |
| `HEDERA_RPC_URL`           | Hardhat | `https://testnet.hashio.io/api`       |

## Commands

### Hardhat

```bash
npm run build
npm run deploy:vesting
npm run create:schedule
npm run claim
```

### Go

```bash
go run ./cmd    # fund vault (skip if sufficient) + associate + claim + print balance
go test ./...   # vesting schedule unit tests
```

## Project layout

```
cmd/main.go                  # full flow: fund vault → associate → claim
contracts/VestingVault.sol
contracts/token-service/     # Hedera HTS precompile libs
internal/hedera/
  client.go                  # SDK client, env helpers
  token.go                   # CreateVestingToken (new projects)
  investor.go                # AssociateToken, balances
  vault.go                   # TransferToVault, ClaimFromVault
internal/vesting/schedule.go # off-chain vest preview
scripts/
  deployVesting.ts
  createSchedule.ts
  claim.ts
```

## Testnet entities (example)

| Entity       | ID            |
| ------------ | ------------- |
| Token BPS    | `0.0.9320359` |
| Treasury     | `0.0.9320077` |
| Investor     | `0.0.9320181` |
| VestingVault | `0.0.9329192` |

Verify: [HashScan Testnet](https://hashscan.io/testnet)

## Notes

- **Go keys** (DER) ≠ **EVM keys** (`0x` + 64 hex).
- Partial vesting requires the **vault contract** — HTS unfreeze is account-level only.
- `artifacts/`, `cache/`, `types/` — Hardhat generated (gitignored).
