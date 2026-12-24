-- колонка с временем отмены транзакции
ALTER TABLE transactions ADD COLUMN cancelled_at TIMESTAMPTZ NULL;
