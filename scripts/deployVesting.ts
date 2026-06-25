import { network } from "hardhat";

// Token BPS 0.0.9320359 → EVM address
const BPS_TOKEN = "0x00000000000000000000000000000000008e37a7";

const { ethers } = await network.create({
  network: "hedera_testnet",
  chainType: "l1",
});

const [deployer] = await ethers.getSigners();
console.log("Deployer:", deployer.address);

const factory = await ethers.getContractFactory("VestingVault");
const vault = await factory.deploy(BPS_TOKEN, {
  gasLimit: 4_000_000,
});
await vault.waitForDeployment();

const address = await vault.getAddress();
console.log("VestingVault deployed to:", address);
console.log("→ HashScan: https://hashscan.io/testnet/contract/" + address);