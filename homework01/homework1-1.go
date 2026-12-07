package homework01

//题目：只出现一次的数字：给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。
// 找出那个只出现了一次的元素。可以使用 for 循环遍历数组，结合 if 条件判断和 map 数据结构来解决，
// 例如通过 map 记录每个元素出现的次数，然后再遍历 map 找到出现次数为1的元素。

// SingleNumber 返回切片中唯一只出现一次的整数。
// 题目保证其余整数都出现两次。先统计次数，再通过次数找答案。
// 时间复杂度为 O(n)，额外空间复杂度为 O(n)，其中 n 是切片的长度。
func SingleNumber(nums []int) int {
	// map 的键是原始数字，值是该数字的出现次数，类似 Java 中的 HashMap<Integer, Integer>。
	counts := make(map[int]int)
	for _, num := range nums {
		// range 返回索引和值，_ 表示这次不需要索引。
		// 还没有记录过的键读出来是 int 的零值 0，所以第一次加一会得到 1。
		counts[num]++
	}

	for num, count := range counts {
		// map 的遍历顺序不固定，符合条件的数只有一个，因此顺序不影响结果。
		if count == 1 {
			return num
		}
	}

	// 题目保证存在答案。输入不符合题意且没有唯一出现的数时，会走到这里。
	return 0
}
