package main

import "errors"

func ValidateRating(r float64) (bool, string) {
	if r < 0.0 {
		return false, "below 0"
	}
	if r > 5.0 {
		return false, "above 5"
	}
	return true, "ok"
}

func Discount(age int) (int, error) {
	if age < 0 {
		return 0, errors.New("Age cannot be negative")
	}
	if age < 18 {
		return 50, nil
	}
	if age < 65 {
		return 0, nil
	}
	return 30, nil
}
