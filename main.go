package main

import (
	"fmt"
)

// type Stack struct {
// 	items []int
// }

// func (s *Stack) Push(item int) {
// 	s.items = append(s.items, item)
// }

// func (s *Stack) Pop() (int, error) {
// 	if len(s.items) == 0 {
// 		return 0, fmt.Errorf("stack is empty")
// 	}
// 	top := s.items[len(s.items)-1]
// 	s.items = s.items[:len(s.items)-1]
// 	return top, nil
// }

// func (s *Stack) Top() (int, error) {
// 	if len(s.items) == 0 {
// 		return 0, fmt.Errorf("stack is empty")
// 	}
// 	return s.items[len(s.items)-1], nil
// }

func maxProduct(nums []int) int {
	if len(nums) < 3 {
		fmt.Println("at least 3 numbers are required")
		return 0
	}

	bubbleSort(nums)

	n := len(nums)

	product1 := nums[n-1] * nums[n-2] * nums[n-3]
	product2 := nums[0] * nums[1] * nums[n-1]

	if product1 > product2 {
		return product1
	}

	return product2

}

func bubbleSort(nums []int) {
	n := len(nums)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if nums[j] > nums[j+1] {
				nums[j], nums[j+1] = nums[j+1], nums[j]
			}
		}
	}
}

func main() {

	nums := []int{-2, -4, 1, 1, 10}

	maxProductValue := maxProduct(nums)

	fmt.Println("Maximum product of three numbers:", maxProductValue)

	// stack := Stack{}

	// stack.Push(1)
	// stack.Push(2)
	// stack.Push(3)

	// fmt.Println(stack.items)

	// top, err := stack.Top()

	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// stack.Pop()

	// fmt.Println(stack.items)
	// stack.Pop()
	// fmt.Println(stack.items)

	// fmt.Println("Top element:", top)
}
