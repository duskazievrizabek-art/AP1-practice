package loan

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

func ValidatePeriod(days int) (bool, string) {
	if days < 1 {
		return false, "a loan must last at least 1 day"
	}
	if days > MaxDays {
		return false, "the maximum is 30 days"
	}
	return true, ""
}

func LateFee(daysLate int) int {
	fee := 0
	for day := 1; day <= daysLate; day++ {
		if day <= GraceDays {
		} else if day <= LowRateUntil {
			fee += RateLow
		} else {
			fee += RateHigh
		}
	}
	if fee > MaxFee {
		fee = MaxFee
	}
	return fee
}
