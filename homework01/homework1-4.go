package homework01

import "unicode/utf8"

//题目：查找字符串数组中的最长公共前缀

// LongestCommonPrefix 返回所有字符串开头共有的最长一段内容。
// 外层遍历第一个字符串的字符，内层检查其他字符串在相同位置的内容。
// 若有 n 个字符串，首个字符串有 m 个字节，最坏时间复杂度为 O(n*m)，额外空间为 O(1)。
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	first := strs[0]
	for start := 0; start < len(first); {
		// Go 字符串的下标和 len 按字节计算。英文字母占 1 字节，
		// 中文等字符通常占多个字节，所以先找出当前完整字符的结束位置。
		_, width := utf8.DecodeRuneInString(first[start:])
		end := start + width

		for _, other := range strs[1:] {
			// 前几个字符都已经匹配，因此其他字符串也可以从同一个字节位置开始比较。
			// 字符串太短或者这一段不同，前缀就结束在当前字符之前。
			if end > len(other) || first[start:end] != other[start:end] {
				return first[:start]
			}
		}

		start = end
	}

	// 第一个字符串的每个字符都匹配成功，整个字符串就是公共前缀。
	return first
}
