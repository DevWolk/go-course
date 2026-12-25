package main

type Item struct {
	Weight, Value int
}

func Knapsack(maximumWeight int, items []Item) int {
	amountOfItems := len(items)
	knapsack := make([][]int, amountOfItems+1)

	for i := range knapsack {
		knapsack[i] = make([]int, maximumWeight+1)
	}

	for currentItem := 1; currentItem <= amountOfItems; currentItem++ {
		for currentItemWeight := 0; currentItemWeight <= maximumWeight; currentItemWeight++ {
			if items[currentItem-1].Weight > currentItemWeight {
				knapsack[currentItem][currentItemWeight] = knapsack[currentItem-1][currentItemWeight]
			} else {
				knapsack[currentItem][currentItemWeight] = max(knapsack[currentItem-1][currentItemWeight], items[currentItem-1].Value+knapsack[currentItem-1][currentItemWeight-items[currentItem-1].Weight])
			}
		}
	}

	return knapsack[amountOfItems][maximumWeight]
}
