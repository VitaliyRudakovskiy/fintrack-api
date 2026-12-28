package handler

import (
	"fintrack-api/internal/transaction"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

func parseFilter(query url.Values) (transaction.Filter, error) {
	var filter transaction.Filter

	if value := query.Get("category_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("category_id must be a number: %w", transaction.ErrValidation)
		}
		filter.CategoryID = &id
	}

	if value := query.Get("author_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("author_id must be a number: %w", transaction.ErrValidation)
		}
		filter.AuthorID = &id
	}

	if value := query.Get("from"); value != "" {
		fromValue, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("from must be in format YYYY-MM-DD: %w", transaction.ErrValidation)
		}
		filter.From = &fromValue
	}

	if value := query.Get("to"); value != "" {
		toValue, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("to must be in format YYYY-MM-DD: %w", transaction.ErrValidation)
		}
		filter.To = &toValue
	}

	if value := query.Get("type"); value != "" {
		filter.Type = &value
	}

	if value := query.Get("limit"); value != "" {
		lim, err := strconv.Atoi(value)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("limit must be a valid int: %w", transaction.ErrValidation)
		}
		filter.Limit = lim
	}

	if value := query.Get("offset"); value != "" {
		off, err := strconv.Atoi(value)
		if err != nil {
			return transaction.Filter{}, fmt.Errorf("offset must be a valid int: %w", transaction.ErrValidation)
		}
		filter.Offset = off
	}

	return filter, nil
}
