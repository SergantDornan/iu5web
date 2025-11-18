-- Заполнение базы данных начальными данными для Лабораторной 4
-- ИСПРАВЛЕННАЯ ВЕРСИЯ: явно указываем ID пользователей

BEGIN;

-- 1) ПОЛЬЗОВАТЕЛИ (3 пользователя) - с явными ID
INSERT INTO users (id, full_name, username, password, moderator)
VALUES
    (1, 'Администратор', 'admin', 'admin', TRUE),
    (2, 'Иванов Андрей', 'andrew', 'andrew', FALSE),
    (3, 'Петров Тестовый', 'testuser', 'testuser', FALSE);

-- Сброс последовательности для users
SELECT pg_catalog.setval('users_id_seq', 3, true);

-- 2) УСЛУГИ ЭЛЕКТРОЛИЗА (5 услуг)
INSERT INTO electrolysis (id, title, text, image_url, status, base_time, base_voltage, material_coefficient)
VALUES
    (1, 'Электролиз меди', 
     'Процесс электролиза медного купороса (CuSO₄) с выделением меди на катоде. Применяется для рафинирования и получения высокочистой меди.',
     'http://localhost:9000/images/card1.png', TRUE, 45, 5.0, 1.25),
    
    (2, 'Электролиз воды', 
     'Разложение воды на водород и кислород под действием электрического тока. Базовая операция в электрохимии.',
     'http://localhost:9000/images/card2.png', TRUE, 30, 3.0, 0.95),
    
    (3, 'Электролиз алюминия', 
     'Получение алюминия из оксида Al₂O₃, растворенного в криолите. Метод Холла-Эру.',
     'http://localhost:9000/images/card3.png', TRUE, 60, 4.5, 1.75),
    
    (4, 'Электролиз хлорида натрия', 
     'Получение хлора, водорода и гидроксида натрия через электролиз рассола. Промышленный процесс производства щелочи.',
     'http://localhost:9000/images/card4.jpg', TRUE, 40, 3.5, 1.10),
    
    (5, 'Электрополировка стали', 
     'Удаление неровностей, заусенцев и окислов с поверхности стальных изделий электрохимическим методом.',
     'http://localhost:9000/images/card1.png', TRUE, 50, 6.0, 1.40);

-- Сброс последовательности для electrolysis
SELECT pg_catalog.setval('electrolysis_id_seq', 5, true);

-- 3) ЗАЯВКИ (ORDERS)
INSERT INTO orders (id, status, creation_date, formation_date, completion_date, creator_id, moderator_id, email, charge, temperature, electrolysis_time, voltage, acidic_solution, stirring, electrode_distance, calculated_value)
VALUES 
    (1, 3, NOW() - INTERVAL '7 days', NOW() - INTERVAL '6 days', NULL, 2, NULL, 'andrew@example.com', 50, 25.5, 60, 12.5, TRUE, TRUE, 5.0, NULL),
    (2, 1, NOW(), NULL, NULL, 1, NULL, 'admin@example.com', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL),
    (3, 2, NOW() - INTERVAL '14 days', NOW() - INTERVAL '13 days', NULL, 3, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL),
    (4, 4, NOW() - INTERVAL '30 days', NOW() - INTERVAL '28 days', NOW() - INTERVAL '25 days', 2, 1, 'andrew@example.com', 75, 28.0, 45, 15.0, FALSE, FALSE, 3.5, 2.8125),
    (5, 5, NOW() - INTERVAL '20 days', NOW() - INTERVAL '19 days', NOW() - INTERVAL '18 days', 3, 1, 'testuser@example.com', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);

-- Сброс последовательности для orders
SELECT pg_catalog.setval('orders_id_seq', 5, true);

-- 4) СВЯЗИ М-М (ORDER_TO_ELECTR)
INSERT INTO order_to_electr (id, order_id, electrolysis_id, description, quantity, sort_order, is_primary)
VALUES 
    (1, 1, 1, 'Требуется провести анализ качества меди после электролиза. Контролировать параметры с повышенной точностью.', 2, 1, TRUE),
    (2, 1, 5, 'Включить дополнительную полировку образца. Использовать щадящий режим электрода.', 1, 2, FALSE),
    (3, 2, 2, 'Пробный электролиз воды в лаборатории с целью обучения студентов.', 3, 1, TRUE),
    (4, 2, 3, 'Добавить получение алюминия в заказ. Проверить температурные параметры.', 1, 2, FALSE),
    (5, 4, 4, 'Производство гидроксида натрия с заданными параметрами качества.', 5, 1, TRUE),
    (6, 4, 5, 'Финишная полировка полученного продукта.', 2, 2, FALSE),
    (7, 5, 3, 'Запрос отклонён из-за недостаточных технических параметров оборудования.', 1, 1, TRUE);

-- Сброс последовательности для order_to_electr
SELECT pg_catalog.setval('order_to_electr_id_seq', 7, true);

COMMIT;