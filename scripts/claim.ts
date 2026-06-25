import { network } from "hardhat";
import { Wallet } from "ethers";

const VAULT = process.env.VESTING_CONTRACT_EVM!;

const { ethers } = await network.create({
  network: "hedera_testnet",
  chainType: "l1",
});

const provider = ethers.provider;
const investor = new Wallet(process.env.EVM_INVESTOR_PRIVATE_KEY!, provider);

const vault = await ethers.getContractAt("VestingVault", VAULT, investor);

const amount = await vault.claimable(investor.address);
console.log("Investor:", investor.address);
console.log("Claimable:", amount.toString());

const tx = await vault.claim({ gasLimit: 500_000 });
await tx.wait();
console.log("✓ claim OK — received", amount.toString(), "BPS");