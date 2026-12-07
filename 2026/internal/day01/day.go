package day01

func Part1(input string) (int, error) {
	values, err := ParseIntList(string)
	if err != nil {
		panic(err)
	}
	counter := make(map[int]int)

	for _, v := range values {
		counter[v]++
	}

	buckets := make([][]int, len(values)+1)

	for k, v := range counter {
		buckets[v] = append(buckets[v], k)
	}

	top := make([]int, 0, 3)

	for i := len(values); i > 0 && len(top) < 3; i-- {
		for _, v := range buckets[i] {
			top = append(top, v)

			if len(top) == 3 {
				break
			}
		}
	}

	if len(top) < 3 {
		return 0
	}

	return top[0] * top[1] * top[2]
}

func Part2(values []int) int {
	counter := make(map[int]int)

	for _, v := range values {
		counter[v]++
	}

	buckets := make([][]int, len(values)+1)

	for k, v := range counter {
		buckets[v] = append(buckets[v], k)
	}

	top := make([]int, 0, 3)

	for i := 1; i < len(values) && len(top) < 3; i++ {
		for _, v := range buckets[i] {
			top = append(top, v)

			if len(top) == 3 {
				break
			}
		}
	}

	if len(top) < 3 {
		return 0
	}

	return top[0] * top[1] * top[2]
}
