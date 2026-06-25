import { network } from "hardhat";

const VAULT = process.env.VESTING_CONTRACT_EVM!;

const { ethers } = await network.create({
  network: "hedera_testnet",
  chainType: "l1",
});

const [admin] = await ethers.getSigners();
const vault = await ethers.getContractAt("VestingVault", VAULT);

// Investor EVM address — lấy từ HashScan account 0.0.9320181
const INVESTOR = process.env.INVESTOR_EVM_ADDRESS!; // điền sau

const total = 100_000n;
const start = BigInt(Math.floor(Date.now() / 1000) - 7 * 30 * 24 * 3600); // 7 tháng trước (demo qua cliff)
const cliff = 6n * 30n * 24n * 3600n;   // 6 tháng
const duration = 18n * 30n * 24n * 3600n; // 18 tháng

console.log("Admin:", admin.address);
const tx = await vault.createSchedule(INVESTOR, total, start, cliff, duration, {
  gasLimit: 500_000,
});
await tx.wait();
console.log("✓ createSchedule OK");