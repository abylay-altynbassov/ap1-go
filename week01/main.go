package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {

	periods := []int{14, 0, -3, 45}

	for i, days := range periods {
		defer fmt.Println("done (defer 1)")
		defer fmt.Println("closing report (defer 2)")
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %d days, valid=%t (%s)\n", i+1, days, ok, msg)
	}

	reader := "guest"
	switch reader {
	case "student":
		fmt.Println("Limit: 14 days")
	case "teacher":
		fmt.Println("Limit: 30 days")
	default:
		fmt.Println("Limit: 7 days")
	}

}
