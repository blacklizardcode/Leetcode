func twoSum(nums []int, target int) []int {
    m := make(map[int]int)
    for i, e := range nums {
        m[e] = i
    }
    for i, e := range nums {
        var n int = target - e
        j, ok := m[n]
        if (ok && j != i) {
            return []int{i, j}
        }
    }

    return []int{}
}