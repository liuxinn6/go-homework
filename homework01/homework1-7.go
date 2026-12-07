package homework01

import "sort"

//题目：合并区间：以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
// 可以先对区间数组按照区间的起始位置进行排序，然后使用一个切片来存储合并后的区间，遍历排序后的区间数组，
// 将当前区间与切片中最后一个区间进行比较，如果有重叠，则合并区间；如果没有重叠，则将当前区间添加到切片中。

// MergeIntervals 合并闭区间，返回按起点排序的互不重叠区间。
// 每个输入区间由两个整数表示，且起点小于或等于终点。
// 时间复杂度为 O(n log n)，复制切片和存放结果需要 O(n) 空间。
func MergeIntervals(intervals [][]int) [][]int {
	// 每个 []int 是一个区间，[][]int 是区间列表。
	// 只复制外层切片，排序会交换区间的顺序。区间内的两个端点在这里仅用于读取。
	ordered := make([][]int, len(intervals))
	copy(ordered, intervals)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i][0] < ordered[j][0]
	})

	merged := make([][]int, 0, len(ordered))
	for _, interval := range ordered {
		start, end := interval[0], interval[1]

		// 起点比结果中最后一个区间的终点还大，说明中间有间隔。
		// 结果为空时，|| 左侧为真，Go 会直接进入分支，避免访问不存在的区间。
		// 追加时新建内层切片，结果可以独立修改。
		if len(merged) == 0 || start > merged[len(merged)-1][1] {
			merged = append(merged, []int{start, end})
			continue
		}

		// 区间已经按起点排序，合并时只需检查是否应该向右延长终点。
		// 两边端点刚好相等时也会合并，例如 [1, 4] 和 [4, 5]。
		last := merged[len(merged)-1]
		if end > last[1] {
			last[1] = end
		}
	}

	return merged
}
