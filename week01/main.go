package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")

	periods := []int{14, 0, -3, 45}
	for i, days := range periods {
		defer fmt.Println("closing report (deferred 2)")
		_, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> (%s)\n", i+1, days, msg)
	}

	reader := "guest"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
