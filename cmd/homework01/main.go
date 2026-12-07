package main

import (
	"fmt"

	"github.com/liuxinn6/go-homework/homework01"
)

// main 从上往下执行要演示的题目。想换题时，调整对应调用前的 //。
func main() {
	demoSingleNumber() // 第1题 只出现一次的数字
	// demoPalindromeNumber()    // 第2题 回文数
	// demoValidParentheses()    // 第3题 有效的括号
	// demoLongestCommonPrefix() // 第4题 最长公共前缀
	// demoPlusOne()             // 第5题 加一
	// demoRemoveDuplicates()    // 第6题 删除有序数组中的重复项
	// demoMergeIntervals()      // 第7题 合并区间
	// demoTwoSum()              // 第8题 两数之和
}

func demoSingleNumber() {
	nums := []int{4, 1, 2, 1, 2}
	result := homework01.SingleNumber(nums)
	fmt.Printf("1. 只出现一次的数字 %d\n", result)
}

func demoPalindromeNumber() {
	number := 1221
	result := homework01.IsPalindrome(number)
	fmt.Printf("2. 回文数 %t\n", result)
}

func demoValidParentheses() {
	input := "({[]})"
	result := homework01.IsValidParentheses(input)
	fmt.Printf("3. 有效的括号 %t\n", result)
}

func demoLongestCommonPrefix() {
	words := []string{"flower", "flow", "flight"}
	result := homework01.LongestCommonPrefix(words)
	fmt.Printf("4. 最长公共前缀 %q\n", result)
}

func demoPlusOne() {
	digits := []int{9, 9}
	result := homework01.PlusOne(digits)
	fmt.Printf("5. 加一 %v\n", result)
}

func demoRemoveDuplicates() {
	nums := []int{0, 0, 1, 1, 2, 2, 3}
	length := homework01.RemoveDuplicates(nums)
	// 去重函数把结果写进原切片的前 length 项，这里只打印这一段。
	fmt.Printf("6. 删除有序数组中的重复项，长度 %d，结果 %v\n", length, nums[:length])
}

func demoMergeIntervals() {
	intervals := [][]int{{8, 10}, {1, 3}, {2, 6}, {15, 18}}
	result := homework01.MergeIntervals(intervals)
	fmt.Printf("7. 合并区间 %v\n", result)
}

func demoTwoSum() {
	nums := []int{2, 7, 11, 15}
	target := 9
	result := homework01.TwoSum(nums, target)
	fmt.Printf("8. 两数之和的下标 %v\n", result)
}
