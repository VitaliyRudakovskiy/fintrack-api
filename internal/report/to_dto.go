package report

import "time"

func ToSummaryDTO(summary Summary) SummaryDTO {
	byCategory := make([]CategoryTotalDTO, 0, len(summary.ByCategory))
	for _, category := range summary.ByCategory {
		byCategory = append(byCategory, ToCategoryTotalDTO(category))
	}

	return SummaryDTO{
		From:         summary.From.Format(time.DateOnly),
		To:           summary.To.Format(time.DateOnly),
		IncomeCents:  summary.IncomeCents,
		ExpenseCents: summary.ExpenseCents,
		BalanceCents: summary.BalanceCents,
		ByCategory:   byCategory,
	}
}

func ToCategoryTotalDTO(total CategoryTotal) CategoryTotalDTO {
	return CategoryTotalDTO{
		CategoryID:  total.CategoryID,
		Name:        total.Name,
		Type:        total.Type,
		AmountCents: total.AmountCents,
	}
}
