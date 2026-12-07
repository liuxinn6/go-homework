package homework01

//题目：删除有序数组中的重复项：给你一个有序数组 nums ，请你原地删除重复出现的元素，
// 使每个元素只出现一次，返回删除后数组的新长度。不要使用额外的数组空间，
// 你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。可以使用双指针法，
// 一个慢指针 i 用于记录不重复元素的位置，一个快指针 j 用于遍历数组，当 nums[i] 与 nums[j] 不相等时，
// 将 nums[j] 赋值给 nums[i + 1]，并将 i 后移一位。

// RemoveDuplicates 原地压缩非递减排序切片中的重复项，并返回有效长度 k。
// 去重后的有效数据占据切片的前 k 个位置，调用者可以通过 nums[:k] 取出。
// 每个数读一次，时间复杂度为 O(n)，额外空间复杂度为 O(1)。
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 第一个数一定保留。write 是下一个可以写入的位置，
	// 因此 nums[write-1] 始终是最近一次保留的值。
	write := 1
	for read := 1; read < len(nums); read++ {
		// 排序保证相同的数都相邻。遇到不同的数时，
		// 把它写到有效部分的末尾，再推进写指针。
		if nums[read] != nums[write-1] {
			nums[write] = nums[read]
			write++
		}
	}

	// 因为下标从 0 开始，下一个写入位置恰好也是已保留的元素个数。
	return write
}
