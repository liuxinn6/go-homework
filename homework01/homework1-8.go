package homework01

//题目：给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数

// TwoSum 返回两个和为 target 的元素的下标，下标从 0 开始。
// 题目保证存在答案。调用时若没有找到配对，函数返回 nil。
// 只遍历输入一次，时间复杂度为 O(n)，哈希表占用 O(n) 额外空间。
func TwoSum(nums []int, target int) []int {
	// map[int]int 类似 Java 的 Map<Integer, Integer>。
	// 这里用数字作为键，用数字出现过的下标作为值。
	seen := make(map[int]int, len(nums))
	for index, num := range nums {
		complement := target - num

		// 查 map 时，第二个返回值 found 表示键是否存在。
		// 这是必要的，因为合法下标 0 也恰好是 int 的默认值。
		if previousIndex, found := seen[complement]; found {
			return []int{previousIndex, index}
		}

		// 先查再存可以保证两个下标不同，也能处理 [3, 3] 配目标 6 的情况。
		seen[num] = index
	}

	return nil
}
