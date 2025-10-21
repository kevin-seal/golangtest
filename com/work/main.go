package main

import "fmt"

func main() {
	var a = []int{1, 2, 3, 2, 3, 4, 4, 5, 5, 6, 5, 6}
	var tMap = make(map[int]int)

	for i := 0; i < len(a); i++ {
		tMap[a[i]]++
	}
	for k, v := range tMap {
		if v == 1 {
			fmt.Printf("只出现一次的数字是：%d,出现的次数是：%d\n", k, v)
		} else {
			fmt.Printf("出现多次的数字是：%d,出现的次数是：%d\n", k, v)
		}
	}
}
