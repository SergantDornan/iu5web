TRUNCATE TABLE order_to_electr, orders, electrolysis, users RESTART IDENTITY CASCADE;

INSERT INTO users (username, password, moderator)
VALUES
('admin', 'admin123', TRUE),      -- id = 1
('andrew', 'pass123', FALSE),     -- id = 2
('testuser', 'testpass', FALSE); -- id = 3


INSERT INTO electrolysis (title, text, image, status, base_time, base_voltage, material_coefficient)
VALUES
('Электролиз меди', 'Процесс электролиза медного купороса (CuSO₄) с выделением меди на катоде.', 'http://localhost:9000/images/card1.png', TRUE, 45, 5.0, 1.25),
('Электролиз воды', 'Разложение воды на водород и кислород.', 'http://localhost:9000/images/card2.png', TRUE, 30, 3.0, 0.95),
('Электролиз алюминия', 'Получение алюминия из оксида Al₂O₃, растворенного в криолите.', 'http://localhost:9000/images/card3.png', TRUE, 60, 4.5, 1.75),
('Электролиз хлорида натрия', 'Получение хлора, водорода и гидроксида натрия.', 'http://localhost:9000/images/card4.jpg', TRUE, 40, 3.5, 1.10),
('Электрополировка стали', 'Удаление неровностей с поверхности изделий.', 'http://localhost:9000/images/card1.png', TRUE, 50, 6.0, 1.40);


-- Order ID 1: Сформированный заказ для пользователя 2
INSERT INTO orders (status, creation_date, creator_id, email, temperature, electrolysis_time, voltage, acidic_solution, stirring, electrode_distance) 
VALUES (3, NOW(), 2, 'andrew@example.com', 25.5, 60, 12.5, TRUE, TRUE, 5.0);

-- Order ID 2: Черновик для пользователя 1 (наш захардкоженный пользователь)
INSERT INTO orders (status, creation_date, creator_id) 
VALUES (1, NOW(), 1);

-- Order ID 3: Удаленный заказ для пользователя 3
INSERT INTO orders (status, creation_date, creator_id) 
VALUES (2, NOW(), 3);


-- Связываем услуги с заказами
-- Две услуги для сформированного заказа (ID 1)
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (1, 1, 'Требуется провести анализ качества меди после электролиза.');
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (1, 5, 'Включить дополнительную полировку образца.');

-- Две услуги для черновика (ID 2) нашего пользователя
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (2, 2, 'Пробный электролиз воды в лаборатории.');
INSERT INTO order_to_electr (order_id, electrolysis_id, description) VALUES (2, 3, 'Добавить получение алюминия в заказ.');
