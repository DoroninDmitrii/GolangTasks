package main

import (
	"fmt"

	containsduplicate "github.com/DoroninDmitrii/neetcode-solutions/arrays-and-hashing/contains_duplicate"
	majorityelement "github.com/DoroninDmitrii/neetcode-solutions/arrays-and-hashing/majority_element"
)

func main() {
	result := containsduplicate.HasDuplicates([]int{1, 2, 3, 1})
	result2 := majorityelement.MajorityElement([]int{5, 2, 3, 2, 2, 2, 2, 5, 5, 5})
	fmt.Println(result)
	fmt.Println(result2)
}
