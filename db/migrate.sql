-- Remove stock_id column and update stocks table
ALTER TABLE stocks DROP COLUMN IF EXISTS stock_id;
