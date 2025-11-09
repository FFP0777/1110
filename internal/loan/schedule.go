package loan

import (
	"math"
	"time"
)

type Item struct {
	Period               int
	Principal            int
	Interest             int
	Amount               int
	DueDate              time.Time
	OutstandingPrincipal int // 期初剩餘本金
}

// 等額本息每期應繳（四捨五入到整數元）
func Payment(principal float64, term int, monthlyRate float64) int {
	if term <= 0 || principal <= 0 {
		return 0
	}
	if monthlyRate == 0 {
		return int(math.Round(principal / float64(term)))
	}
	pow := math.Pow(1+monthlyRate, float64(term))
	p := principal * (monthlyRate * pow) / (pow - 1)
	return int(math.Round(p))
}

// 產生「以撥款日為錨」的等額本息攤還表（EOM 規則、最後一期 ±1 微調）
func BuildScheduleAnchored(principal int, term int, annualRate float64, disbursementDate time.Time) []Item {
	items := make([]Item, 0, term)
	if principal <= 0 || term <= 0 || annualRate < 0 {
		return items
	}

	P := float64(principal)
	r := (annualRate / 100.0) / 12.0
	payment := Payment(P, term, r)

	remaining := P
	for i := 1; i <= term; i++ {
		due := AddMonthsAnchored(disbursementDate, i)

		// 期初剩餘本金
		outstanding := int(math.Round(remaining))

		interest := int(math.Round(remaining * r))
		principalPart := payment - interest
		amount := payment

		if i == term {
			// 最後一期把剩餘本金結清，並盡量貼齊固定應繳
			settle := int(math.Round(remaining))
			delta := payment - (settle + interest)
			principalPart = settle + delta
			if principalPart < 0 {
				principalPart = 0
			}
			amount = principalPart + interest
			remaining = 0
		} else {
			if float64(principalPart) > remaining {
				principalPart = int(math.Round(remaining))
			}
			remaining -= float64(principalPart)
			if remaining < 1e-6 {
				remaining = 0
			}
		}

		items = append(items, Item{
			Period:               i,
			Principal:            principalPart,
			Interest:             interest,
			Amount:               amount,
			DueDate:              due,
			OutstandingPrincipal: outstanding,
		})
	}

	return items
}

func SumAmount(items []Item) int {
	total := 0
	for _, it := range items {
		total += it.Amount
	}
	return total
}
