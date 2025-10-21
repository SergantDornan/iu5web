BEGIN;

-- 1) Пользователи: 1 — создатель (guest/demo), 2 — модератор, 3 — обычный пользователь
INSERT INTO users (username, password, moderator)
VALUES
('admin', 'admin123', TRUE),      -- id = 1 (модератор)
('andrew', 'pass123', FALSE),     -- id = 2 (создатель для сформированных заказов)
('testuser', 'testpass', FALSE);  -- id = 3

-- 2) Услуги (status теперь bigint: 1=активна, 9=удалена)
-- Обновите название колонки изображения на вашу (image или image_url) по вашей схеме
INSERT INTO electrolysis (title, text, image, status, base_time, base_voltage, material_coefficient)
VALUES
('Электролиз меди', 'Процесс электролиза медного купороса (CuSO₄) с выделением меди на катоде.', 'http://localhost:9000/images/card1.png', 1, 45, 5.0, 1.25),
('Электролиз воды', 'Разложение воды на водород и кислород.', 'http://localhost:9000/images/card2.png', 1, 30, 3.0, 0.95),
('Электролиз алюминия', 'Получение алюминия из оксида Al₂O₃, растворенного в криолите.', 'http://localhost:9000/images/card3.png', 1, 60, 4.5, 1.75),
('Электролиз хлорида натрия', 'Получение хлора, водорода и гидроксида натрия.', 'http://localhost:9000/images/card4.jpg', 1, 40, 3.5, 1.10),
('Электрополировка стали', 'Удаление неровностей с поверхности изделий.', 'http://localhost:9000/images/card1.png', 1, 50, 6.0, 1.40);

-- 3) Заявки (статусы по вашей consts: 1=черновик, 2=удалён, 3=сформирован, 4=завершён, 5=отклонён)
-- Заказ 1: Сформированная заявка пользователя id=2, с датой формирования (formation_date)
INSERT INTO orders (status, creation_date, formation_date, creator_id, email, temperature, electrolysis_time, voltage, acidic_solution, stirring, electrode_distance)
VALUES (3, NOW(), NOW(), 2, 'andrew@example.com', 25.5, 60, 12.5, TRUE, TRUE, 5.0);

-- Заказ 2: Черновик для модератора id=1 (как «закреплённый» пользователь-создатель в ЛР-3)
INSERT INTO orders (status, creation_date, creator_id)
VALUES (1, NOW(), 1);

-- Заказ 3: Удалённый для пользователя id=3
INSERT INTO orders (status, creation_date, creator_id)
VALUES (2, NOW(), 3);

-- 4) Связи м-м (минимум описание; при наличии доп. полей quantity/sort_order/is_primary можно добавить их)
-- Для сформированной заявки (order_id = 1)
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (1, 1, 'Требуется провести анализ качества меди после электролиза.');
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (1, 5, 'Включить дополнительную полировку образца.');

-- Для черновика (order_id = 2)
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (2, 2, 'Пробный электролиз воды в лаборатории.');
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (2, 3, 'Добавить получение алюминия в заказ.');

COMMIT;
