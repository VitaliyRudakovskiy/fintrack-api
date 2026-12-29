-- связь двух записей одной операции (например, пополнения копилки)
ALTER TABLE ledger_entries ADD COLUMN pair_entry_id BIGINT NULL REFERENCES ledger_entries(id);
