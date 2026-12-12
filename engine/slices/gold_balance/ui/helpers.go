package ui

import "strconv"

func itoa(n int) string { return strconv.Itoa(n) }

func i64toa(n int64) string { return strconv.FormatInt(n, 10) }

// credit is the gold column of a purchase: the amount, or nothing for a
// spend.
func credit(amount int) string {
	if amount > 0 {
		return "+" + strconv.Itoa(amount)
	}
	return ""
}

// action is the action column of a spend: the gold paid, or nothing for a
// purchase.
func action(amount int) string {
	if amount < 0 {
		return strconv.Itoa(amount)
	}
	return ""
}
