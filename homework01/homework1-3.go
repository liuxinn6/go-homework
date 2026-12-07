package homework01

//题目：给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串，判断字符串是否有效

// IsValidParentheses 判断圆括号、花括号和方括号的类型及嵌套顺序是否正确。
// 最晚打开的括号必须最先关闭，因此用切片实现后进先出的栈。
// 时间复杂度为 O(n)，最坏情况下的额外空间复杂度为 O(n)。
func IsValidParentheses(s string) bool {
	// expectedClosers 的最后一个元素是当前最先需要遇到的右括号。
	// nil 切片的长度是 0，可以直接用 append 往里放元素。
	var expectedClosers []rune

	for _, bracket := range s {
		switch bracket {
		case '(':
			expectedClosers = append(expectedClosers, ')')
		case '{':
			expectedClosers = append(expectedClosers, '}')
		case '[':
			expectedClosers = append(expectedClosers, ']')
		default:
			// 栈空时说明当前字符没有可匹配的左括号。
			// || 会短路求值，所以栈空时不会访问下标 len-1。
			if len(expectedClosers) == 0 || expectedClosers[len(expectedClosers)-1] != bracket {
				return false
			}
			// 切片右边界不包含在结果中，因此这里正好去掉最后一个元素。
			expectedClosers = expectedClosers[:len(expectedClosers)-1]
		}
	}

	// 栈里还有元素就说明有左括号没有关闭。空字符串也符合配对条件。
	return len(expectedClosers) == 0
}
