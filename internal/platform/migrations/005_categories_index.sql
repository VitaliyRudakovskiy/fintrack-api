CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name_type_unique
	ON categories (lower(trim(name)), type);
