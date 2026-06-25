import "dotenv/config";
import hardhatToolboxMochaEthers from "@nomicfoundation/hardhat-toolbox-mocha-ethers";
import { defineConfig } from "hardhat/config";

const evmPrivateKey = process.env.EVM_PRIVATE_KEY;

export default defineConfig({
  plugins: [hardhatToolboxMochaEthers],
  solidity: {
    profiles: {
      default: {
        version: "0.8.28",
      },
    },
  },
  networks: {
    hedera_testnet: {
      type: "http",
      chainType: "l1",
      chainId: 296,
      gas: 4000000,
      url: process.env.HEDERA_RPC_URL ?? "https://testnet.hashio.io/api",
      accounts: evmPrivateKey ? [evmPrivateKey] : [],
    },
  },
});
