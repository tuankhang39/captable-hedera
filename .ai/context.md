# Project — Hedera SAFE+T Context Document

> Use this file as context when coding in VSCode.

> Update "Completed" and "Next Steps" after finishing each step.

---

## Project Overview

BlockProp tokenizes SAFE+T cap tables on Hedera.

Investor signs SAFE+T → tokens held in **VestingVault** → investor **claims** vested amount over time.

**Network:** Hedera Testnet

**Go SDK:** `github.com/hiero-ledger/hiero-sdk-go/v2/sdk`

**Solidity:** Hardhat 3 + `@nomicfoundation/hardhat-toolbox-mocha-ethers`

---

## System Architecture (current)

```

Backend creates HTS Token per project (FreezeDefault=true)

        ↓

Treasury mints → transfers BPS into VestingVault contract (Go: TransferToVault)

        ↓

Admin calls createSchedule(investor, total, cliff, duration) on vault (Hardhat)

        ↓

Investor associates token (Go: AssociateToken)

        ↓

Investor calls claim() on vault → receives only vested tokens (Go or Hardhat)

```

### Components

| Component | Role |

|---|---|

| HTS Token BPS | 1 fungible token per project |

| Treasury | Mints, funds vault, creates schedules (admin) |

| VestingVault | Holds tokens, enforces cliff + linear vest, `claim()` |

| Investor wallet | Associates token, calls `claim()` |

| `vesting/schedule.go` | Off-chain vest math (reference / API; on-chain logic in Solidity) |

### Why vault instead of unfreeze?

HTS freeze/unfreeze is **account-level** — cannot unlock 30k of 100k in a wallet.

Vault holds full allocation; `claim()` transfers only the vested portion.

---

## Code Structure

```

captable-hedera/

├── cmd/main.go                       ← associate + ClaimFromVault

├── contracts/

│   ├── VestingVault.sol

│   └── token-service/                ← Hedera HTS precompile libs

├── internal/hedera/

│   ├── client.go

│   ├── token.go                      ← CreateVestingToken

│   ├── investor.go                   ← AssociateToken, MintAndTransfer (legacy demo)

│   └── vault.go                      ← TransferToVault, ClaimFromVault

├── internal/vesting/schedule.go

├── scripts/

│   ├── deploy-vesting.ts

│   ├── createSchedule.ts

│   └── claim.ts

├── hardhat.config.ts

└── .env

```

### Import pattern

```go

hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"

```

### Env variables

```

# Go (DER keys)

HEDERA_ACCOUNT_ID, HEDERA_PRIVATE_KEY

HEDERA_TOKEN_ID

INVESTOR_ACCOUNT_ID, INVESTOR_PRIVATE_KEY

VESTING_CONTRACT_ID



# Hardhat (ECDSA 0x + 64 hex)

EVM_PRIVATE_KEY, HEDERA_RPC_URL

VESTING_CONTRACT_EVM

INVESTOR_EVM_ADDRESS, EVM_INVESTOR_PRIVATE_KEY

```

---

## Completed ✓

- [x] HTS token BPS `0.0.9320359` on Testnet (FreezeDefault=true)

- [x] Treasury `0.0.9320077`, investor `0.0.9320181`

- [x] Go: associate, mint/transfer (legacy demo), `TransferToVault`

- [x] `VestingVault.sol` — cliff + linear vest + `claim()` via HTS precompile

- [x] Deploy vault `0.0.9329192` / `0x14eee59011741aE45DC7C02562B8458B6Fdf29B9`

- [x] Fund vault with 100k BPS

- [x] `createSchedule` for investor (100k, cliff 6mo, vest 18mo)

- [x] Claim via Hardhat (`npm run claim`) — +5,556 BPS

- [x] Claim via Go (`ClaimFromVault` in `vault.go`)

- [x] `main.go` cleaned — associate → claim → print balance

---

## Next Steps

- [ ] Hardhat tests: `test/VestingVault.test.ts` (cliff, partial claim, double claim)

- [ ] Production onboarding: mint → vault only (skip direct investor transfer)

- [ ] Multiple investors per vault (mapping by schedule ID)

- [ ] DB-backed schedules + admin API

- [ ] Optional: Sourcify verify contract on HashScan

---

## Vesting Logic

On-chain (`VestingVault.sol`): seconds-based linear vest after cliff.

Off-chain reference (`internal/vesting/schedule.go`): month-based approximation.

Example: 100,000 tokens, 6-month cliff, 18-month vest

→ Month 7: ~5,556 vested → claimable if not yet claimed.

---

## Key Notes

**FreezeDefault=true** — accounts freeze on associate/receive; vault must be unfrozen before/after receiving BPS (`TransferToVault` handles this).

**Associate before receive** — investor must `TokenAssociateTransaction` before `claim()`.

**Go keys ≠ EVM keys** — Go uses DER (`302e...`); Hardhat uses ECDSA (`0x` + 64 hex).

**HashScan** — use direct URLs, not `curl` on search SPA:

- `https://hashscan.io/testnet/contract/{contractId}`

- `https://hashscan.io/testnet/token/{tokenId}`

- `https://hashscan.io/testnet/account/{accountId}`

**Mirror Node Testnet**

```

https://testnet.mirrornode.hedera.com/api/v1/tokens/{tokenId}

https://testnet.mirrornode.hedera.com/api/v1/accounts/{accountId}

https://testnet.mirrornode.hedera.com/api/v1/contracts/{contractId}

```

---

## Typical command flow

```bash

npm run build

npm run deploy:vesting          # once

# Go: TransferToVault (fund vault)

npm run create:schedule         # per investor

npm run claim                   # investor (Hardhat)

go run ./cmd                    # investor (Go)

```
