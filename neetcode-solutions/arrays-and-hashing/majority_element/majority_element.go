package majorityelement

func MajorityElement(nums []int) []int {
	count := make(map[int]int)

	for _, num := range nums {
		count[num]++
	}

	res := []int{}

	for key, value := range count {
		if value > len(nums)/3 {
			res = append(res, key)
		}
	}

	return res
}
