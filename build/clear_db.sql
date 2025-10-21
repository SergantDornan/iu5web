BEGIN;

-- 0) Приводим electrolysis.status к bigint, если колонка была boolean
DO $$
DECLARE v_type text;
BEGIN
  SELECT data_type
    INTO v_type
  FROM information_schema.columns
  WHERE table_schema = 'public' AND table_name = 'electrolysis' AND column_name = 'status';

  IF v_type = 'boolean' THEN
    -- Явное сопоставление: TRUE -> 1 (активна), FALSE -> 9 (удалена)
    EXECUTE $alter$
      ALTER TABLE electrolysis
        ALTER COLUMN status TYPE bigint
        USING (CASE WHEN status = TRUE THEN 1 ELSE 9 END),
        ALTER COLUMN status SET NOT NULL,
        ALTER COLUMN status SET DEFAULT 1
    $alter$;
  END IF;
END $$;

-- 1) Очищаем таблицы и сбрасываем идентификаторы
TRUNCATE TABLE order_to_electr, orders, electrolysis, users RESTART IDENTITY CASCADE;

COMMIT;
