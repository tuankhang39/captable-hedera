// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "./token-service/HederaTokenService.sol";

contract VestingVault is HederaTokenService {
    int64 internal constant HTS_SUCCESS = 22;

    address public immutable admin;
    address public immutable token;
    
    struct Schedule {
        uint64 total;    // tổng token investor được vest (vd: 100_000)
        uint64 claimed;  // đã claim bao nhiêu
        uint64 start;    // thời điểm bắt đầu (unix timestamp)
        uint64 cliff;    // chờ bao lâu trước khi vest (giây)
        uint64 duration; // vest linear bao lâu sau cliff (giây)
        bool   exists;   // đã tạo schedule chưa
    }

    mapping(address => Schedule) public schedules;
    constructor(address tokenAddress) {
        admin = msg.sender;
        token = tokenAddress;
        int response = associateToken(address(this), token);
        require(response == HTS_SUCCESS, "associate failed");
    }
    modifier onlyAdmin() {
        require(msg.sender == admin, "not admin");
        _;
    }

    function createSchedule(
        address investor,
        uint64 totalAmount,
        uint64 startTime,
        uint64 cliffSeconds,
        uint64 vestingSeconds
    ) external onlyAdmin {
        require(investor != address(0), "zero investor");
        require(totalAmount > 0, "zero amount");
        require(vestingSeconds > 0, "zero duration");
        require(!schedules[investor].exists, "schedule exists");

        schedules[investor] = Schedule({
            total: totalAmount,
            claimed: 0,
            start: startTime,
            cliff: cliffSeconds,
            duration: vestingSeconds,
            exists: true
        });
    }
    function vestedAmount(address investor) public view returns (uint64) {
        Schedule memory s = schedules[investor];
        if (!s.exists) {
            return 0;
        }

        if (block.timestamp < s.start + s.cliff) {
            return 0;
        }

        uint256 elapsed = block.timestamp - s.start - s.cliff;
        if (elapsed >= s.duration) {
            return s.total;
        }

        return uint64((uint256(s.total) * elapsed) / s.duration);
    }
    function claimable(address investor) public view returns (uint64) {
        uint64 vested = vestedAmount(investor);
        uint64 already = schedules[investor].claimed;
        if (vested <= already) {
            return 0;
        }
        return vested - already;
    }
    function claim() external {
        uint64 amount = claimable(msg.sender);
        require(amount > 0, "nothing to claim");

        schedules[msg.sender].claimed += amount;

        int response = transferToken(
            token,
            address(this),
            msg.sender,
            int64(amount)
        );
        require(response == HTS_SUCCESS, "transfer failed");
    }
}