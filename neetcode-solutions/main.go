package main

import (
	"fmt"

	containsduplicate "github.com/DoroninDmitrii/neetcode-solutions/arrays-and-hashing/contains_duplicate"
)

func main() {
	result := containsduplicate.HasDuplicates([]int{1, 2, 3, 1})
	fmt.Println(result)
}
