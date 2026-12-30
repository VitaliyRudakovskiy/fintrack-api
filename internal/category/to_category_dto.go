package category

func ToCategoryDTO(category Category) CategoryDTO {
	return CategoryDTO{
		ID:        category.ID,
		Name:      category.Name,
		Type:      category.Type,
		Color:     category.Color,
		Icon:      category.Icon,
		CreatedAt: category.CreatedAt.UTC(),
		UpdatedAt: category.UpdatedAt.UTC(),
	}
}
