package transaction

func ToTransactionDTO(tr Transaction) TransactionDTO {
	return TransactionDTO{
		ID:          tr.ID,
		AmountCents: tr.AmountCents,
		Type:        tr.Type,
		CategoryID:  tr.CategoryID,
		Date:        tr.Date,
		Note:        tr.Note,
		AuthorID:    tr.AuthorID,
		Source:      tr.Source,
		CreatedAt:   tr.CreatedAt,
	}
}
