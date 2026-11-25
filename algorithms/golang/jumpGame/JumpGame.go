// Source : https://leetcode.com/problems/jump-game
// Author : BradleyZhang
// Date   : 2026-11-25

/*****************************************************************************************************
 *
 * You are given an integer array nums. You are initially positioned at the array's first index, and
 * each element in the array represents your maximum jump length at that position.
 *
 * Return true if you can reach the last index, or false otherwise.
 *
 * Example 1:
 *
 * Input: nums = [2,3,1,1,4]
 * Output: true
 * Explanation: Jump 1 step from index 0 to 1, then 3 steps to the last index.
 *
 * Example 2:
 *
 * Input: nums = [3,2,1,0,4]
 * Output: false
 * Explanation: You will always arrive at index 3 no matter what. Its maximum jump length is 0, which
 * makes it impossible to reach the last index.
 *
 * Constraints:
 *
 * 	1 <= nums.length <= 10^4
 * 	0 <= nums[i] <= 10^5
 ******************************************************************************************************/
package jumpgame

func canJump(nums []int) bool {
	farthest := 0
	last := len(nums) - 1

	for i, jump := range nums {
		if i > farthest {
			return false
		}
		farthest = max(farthest, i+jump)
		if farthest >= last {
			return true
		}
	}

	return true
}

// 追踪当前可达的最远位置
func canJumpBackup(nums []int) bool {
	if len(nums) < 2 {
		return true
	}
	var farthest int
	target := len(nums) - 1
	for i := 0; i < len(nums)-1; i++ {
		n := nums[i]
		if n == 0 {
			if farthest > i {
				continue
			} else {
				return false
			}
		}
		farthest = max(farthest, i+n)
		if farthest >= target {
			return true
		}
	}
	return false
}
