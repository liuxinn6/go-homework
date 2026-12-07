package homework01

//回文数：判断一个整数是否是回文数
//考察：数字操作、条件判断题目：

// IsPalindrome 判断整数 x 从左往右读和从右往左读是否相同。
// 只反转后半部分数字，避免把整个整数反转时溢出。
// 若 x 有 d 位数字，时间复杂度为 O(d)，额外空间复杂度为 O(1)。
func IsPalindrome(x int) bool {
	// 负数的负号无法和数字的最后一位匹配。
	// 非零整数如果以 0 结尾，反过来就会以 0 开头，也无法匹配。
	if x < 0 || (x != 0 && x%10 == 0) {
		return false
	}

	reversedHalf := 0
	for x > reversedHalf {
		// x % 10 取出最右一位，乘 10 将已经反转的数字左移一位。
		reversedHalf = reversedHalf*10 + x%10
		// 整数除法会丢掉小数部分，相当于去掉 x 最右边的一位。
		x /= 10
	}

	// 偶数位直接比较两半，例如 1221 拆成 12 和 12。
	// 奇数位让反转部分除以 10 去掉中间一位，例如 12321 拆成 12 和 123。
	return x == reversedHalf || x == reversedHalf/10
}
