package loan

const MaxDays = 30

func ValidatePeriod(days int) (bool, string) {
	if days <= 0 {
		return false, "period cannot be negative"
	}
	if days == 0 {
		return false, "period must be at least 1 day"
	}
	if days > MaxDays {
		return false, "period is no longer than 30 days"
	}
	return true, "ok"
}
