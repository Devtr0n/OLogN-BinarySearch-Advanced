package main

import "fmt"

func binarySearch(needle int, haystack []int, searchFront bool) int {

	// initialize the low and high point values, and default result value
	low := 0
	high := len(haystack) - 1
	result := -1

	// iterate through the array, from low to high
	for low <= high {

		// find the middle index
		mid := low + (high-low)/2

		// when 'needle' is found at the middle of the array...
		if haystack[mid] == needle {

			// ...assign the middle index to the result placeholder (do not move the ladder, stay put for now)
			result = mid

			// determine which side of the sorted array to calculate
			if searchFront {
				high = mid - 1 // search from the front, move down the ladder
			} else {
				low = mid + 1 // search from the end, move up the ladder
			}

		} else if needle < haystack[mid] { // ...when 'needle' is smaller than the middle value
			// recalculate the 'high', move down the ladder
			high = mid - 1
		} else { // ...otherwise, 'needle' is larger than the middle value
			// recalculate the 'low', move up the ladder
			low = mid + 1
		}
	}

	// return the calculated result (or -1 when nothing is found)
	return result
}

func main() {
	items := []int{-100, -10, -6, -3, -2, -1, -1, 0, 0, 0, 0, 3, 5, 6, 10, 40}

	firstIdx := binarySearch(0, items, true)
	lastIdx := binarySearch(0, items, false)

	// calculate the number of occurrences, accounting for values not found
	count := 0
	if firstIdx != -1 {
		count = (lastIdx - firstIdx) + 1
	}

	fmt.Println(count) // should be '4', since there are 4 zeros in the array
}
