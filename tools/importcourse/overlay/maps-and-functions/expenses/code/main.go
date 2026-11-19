package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	records := []Record{
		{Day: 1, Amount: 15, Category: "groceries"},
		{Day: 11, Amount: 300, Category: "utility-bills"},
		{Day: 12, Amount: 28, Category: "groceries"},
		{Day: 26, Amount: 300, Category: "university"},
		{Day: 28, Amount: 1300, Category: "rent"},
	}
	period := DaysPeriod{From: 1, To: 15}

	if byPeriod := ByDaysPeriod(period); byPeriod != nil {
		fmt.Printf("Filter(records, ByDaysPeriod(%+v)) = %+v\n", period, Filter(records, byPeriod))
	} else {
		fmt.Printf("ByDaysPeriod(%+v) = nil\n", period)
	}

	if byCategory := ByCategory("groceries"); byCategory != nil {
		fmt.Printf("Filter(records, ByCategory(%q)) = %+v\n", "groceries", Filter(records, byCategory))
	} else {
		fmt.Printf("ByCategory(%q) = nil\n", "groceries")
	}

	fmt.Printf("TotalByPeriod(records, %+v) = %v\n", period, TotalByPeriod(records, period))

	total, err := CategoryExpenses(records, period, "groceries")
	fmt.Printf("CategoryExpenses(records, %+v, %q) = %v, %v\n", period, "groceries", total, err)

	total, err = CategoryExpenses(records, period, "food")
	fmt.Printf("CategoryExpenses(records, %+v, %q) = %v, %v\n", period, "food", total, err)
}
