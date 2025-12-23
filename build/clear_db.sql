-- Очистка базы данных
-- Удаляет все данные из таблиц и сбрасывает автоинкрементные счетчики

BEGIN;

-- Очищаем данные в порядке, соответствующем внешним ключам (от зависимых к главным)

-- 1) Удаляем связи м-м
TRUNCATE TABLE order_to_electr RESTART IDENTITY CASCADE;

-- 2) Удаляем медиа файлы (новая таблица, зависит от electrolysis)
TRUNCATE TABLE media RESTART IDENTITY CASCADE;

-- 3) Удаляем заявки
TRUNCATE TABLE orders RESTART IDENTITY CASCADE;

-- 4) Удаляем услуги электролиза
TRUNCATE TABLE electrolysis RESTART IDENTITY CASCADE;

-- 5) Удаляем пользователей
TRUNCATE TABLE users RESTART IDENTITY CASCADE;

-- Проверяем последовательности (sequences) и сбрасываем их в 1
SELECT setval('users_id_seq', 1, FALSE);
SELECT setval('electrolysis_id_seq', 1, FALSE);
SELECT setval('media_id_seq', 1, FALSE); -- Новый счетчик для Media
SELECT setval('orders_id_seq', 1, FALSE);
SELECT setval('order_to_electr_id_seq', 1, FALSE);

COMMIT;
