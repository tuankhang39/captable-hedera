# Project — Hedera SAFE+T Context Document

> Use this file as context when coding in VSCode.

---

## Project Overview

Project tokenizes SAFE+T cap tables on Hedera.
Investor signs SAFE+T → tokens held in **VestingVault** → investor **claims** vested amount over time.

**Network:** Hedera Testnet  
**Go SDK:** `github.com/hiero-ledger/hiero-sdk-go/v2/sdk`  
**Solidity:** Hardhat 3 + `@nomicfoundation/hardhat-toolbox-mocha-ethers`

---

## System Architecture

```
Backend creates HTS Token per project (FreezeDefault=true)
        ↓
Treasury → TransferToVault (Go, idempotent)
        ↓
Admin createSchedule on vault (Hardhat)
        ↓
Investor AssociateToken + claim() (Go or Hardhat)
```

### Components

| Component             | Role                                                |
| --------------------- | --------------------------------------------------- |
| HTS Token BPS         | 1 fungible token per project                        |
| Treasury              | Mints, funds vault, admin schedules                 |
| VestingVault          | Holds tokens, cliff + linear vest, `claim()`        |
| Investor wallet       | Associates token, calls `claim()`                   |
| `vesting/schedule.go` | Off-chain vest preview (on-chain logic in Solidity) |

### Why vault instead of unfreeze?

HTS freeze/unfreeze is **account-level**. Vault + `claim()` enables partial unlock.

---

## Code Structure

```
captable-hedera/
├── cmd/main.go              ← fund vault + associate + claim
├── contracts/
│   ├── VestingVault.sol
│   └── token-service/
├── internal/hedera/
│   ├── client.go
│   ├── token.go             ← CreateVestingToken
│   ├── investor.go          ← AssociateToken, balances
│   └── vault.go             ← TransferToVault (idempotent), ClaimFromVault
├── internal/vesting/schedule.go
├── scripts/
│   ├── deployVesting.ts
│   ├── createSchedule.ts
│   └── claim.ts
└── hardhat.config.ts
```

### Env variables

```
# Go (DER keys)
HEDERA_ACCOUNT_ID, HEDERA_PRIVATE_KEY, HEDERA_TOKEN_ID
INVESTOR_ACCOUNT_ID, INVESTOR_PRIVATE_KEY
VESTING_CONTRACT_ID

# Hardhat (ECDSA 0x + 64 hex)
EVM_PRIVATE_KEY, HEDERA_RPC_URL, VESTING_CONTRACT_EVM
INVESTOR_EVM_ADDRESS, EVM_INVESTOR_PRIVATE_KEY
```

---

## Completed ✓

- [x] HTS token BPS `0.0.9320359` (FreezeDefault=true)
- [x] Treasury `0.0.9320077`, investor `0.0.9320181`
- [x] `VestingVault.sol` deployed `0.0.9329192`
- [x] `TransferToVault` + idempotency (skip if vault >= allocation)
- [x] `createSchedule` + claim (Hardhat + Go)
- [x] Phase 1 removed (`MintAndTransfer`, `UnfreezeInvestor`, Step1Check)

---

## Next Steps

- [ ] Hardhat tests: `test/VestingVault.test.ts`
- [ ] Multiple investors per vault
- [ ] DB-backed schedules + admin API
- [ ] Sourcify verify on HashScan

---

## Typical command flow

```bash
npm run build
npm run deploy:vesting     # once
go run ./cmd               # fund (idempotent) + associate + claim
npm run create:schedule    # per investor, before first claim
npm run claim              # optional: Hardhat claim
```

---

## Key Notes

- **TransferToVault idempotent:** skips if vault balance >= target amount.
- **createSchedule** must run before investor's first successful claim.
- **FreezeDefault=true:** vault unfreeze before/after receive in `TransferToVault`.
- **Go keys ≠ EVM keys.**

**HashScan:** `https://hashscan.io/testnet/contract/{id}` (not search SPA via curl)

**Mirror Node:**

```
https://testnet.mirrornode.hedera.com/api/v1/tokens/{tokenId}
https://testnet.mirrornode.hedera.com/api/v1/accounts/{accountId}
https://testnet.mirrornode.hedera.com/api/v1/contracts/{contractId}
```
