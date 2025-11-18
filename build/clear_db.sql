-- Очистка базы данных для Лабораторной 4
-- Удаляет все данные из таблиц и сбрасывает автоинкрементные счетчики

BEGIN;

-- Очищаем данные в порядке, соответствующем внешним ключам
-- Сначала удаляем связи (order_to_electr), потом заказы, затем электролизы и пользователей

-- 1) Удаляем все связи м-м (нет внешних ключей на них)
TRUNCATE TABLE order_to_electr RESTART IDENTITY CASCADE;

-- 2) Удаляем все заявки (имеют внешние ключи на users, но каскадное удаление обработает это)
TRUNCATE TABLE orders RESTART IDENTITY CASCADE;

-- 3) Удаляем все услуги электролиза
TRUNCATE TABLE electrolysis RESTART IDENTITY CASCADE;

-- 4) Удаляем всех пользователей
TRUNCATE TABLE users RESTART IDENTITY CASCADE;

-- Альтернативный вариант с одной командой (если поддерживается):
-- TRUNCATE TABLE order_to_electr, orders, electrolysis, users RESTART IDENTITY CASCADE;

-- Проверяем последовательности (sequences) и сбрасываем их
-- Это необходимо для корректной работы SERIAL/BIGSERIAL полей
SELECT setval('users_id_seq', 1, FALSE);
SELECT setval('electrolysis_id_seq', 1, FALSE);
SELECT setval('orders_id_seq', 1, FALSE);
SELECT setval('order_to_electr_id_seq', 1, FALSE);

COMMIT;