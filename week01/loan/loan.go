package loan

const maxDays = 30

func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "Days cannot be negative"
	}
	if days == 0 {
		return false, "Days must be at least one"
	}
	if days > maxDays {
		return false, "Days cannot exceed the max days"
	}
	return true, "ok"
}
