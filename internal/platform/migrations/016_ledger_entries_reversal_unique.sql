-- одну запись журнала можно отменить только один раз
CREATE UNIQUE INDEX IF NOT EXISTS uq_ledger_entries_reversal_of_id ON ledger_entries (reversal_of_id);
