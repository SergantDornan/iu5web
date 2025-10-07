TRUNCATE TABLE order_to_electr, orders, electrolysis, users RESTART IDENTITY CASCADE;

INSERT INTO users (username, password, moderator)
VALUES
('admin', 'admin123', TRUE),
('andrew', 'pass123', FALSE),
('testuser', 'testpass', FALSE);


INSERT INTO electrolysis (title, text, image, status, duration)
VALUES
('Электролиз меди', 'Процесс электролиза медного купороса (CuSO₄) с выделением меди на катоде.', 'http://localhost:9000/images/card1.png', TRUE, 45),
('Электролиз воды', 'Разложение воды на водород и кислород при пропускании тока через раствор электролита.', 'http://localhost:9000/images/card2.png', TRUE, 30),
('Электролиз алюминия', 'Электролитическое получение алюминия из оксида Al₂O₃, растворенного в криолите.', 'http://localhost:9000/images/card3.png', TRUE, 60),
('Электролиз хлорида натрия', 'Электролиз раствора NaCl для получения хлора, водорода и гидроксида натрия.', 'http://localhost:9000/images/card4.jpg', TRUE, 40),
('Электрополировка стали', 'Удаление неровностей и загрязнений с поверхности металлических изделий.', 'http://localhost:9000/images/card1.png', TRUE, 50);


INSERT INTO orders 
(status, creation_date, creator_id, moderator, charge, email, temperature, electrolysis_time, voltage, acidic_solution, stirring, electrode_distance)
VALUES
(3, NOW(), 2, FALSE, 2500, 'andrew@example.com', 25.5, 60, 12.5, TRUE, TRUE, 5.0),
(1, NOW(), 3, FALSE, NULL, 'testuser@example.com', 20.0, 30, 5.0, FALSE, FALSE, 3.2),
(2, NOW(), 3, FALSE, 1800, 'testuser@example.com', 22.0, 45, 10.0, TRUE, FALSE, 4.0);  -- удаленная(status = 2)


-- связи
INSERT INTO order_to_electr (order_id, electrolysis_id, description)
VALUES
(1, 1, 'Требуется провести анализ качества меди после электролиза.'), -- можно посмотреть
(1, 5, 'Включить дополнительную полировку образца.'), -- можно посмотреть
(2, 2, 'Пробный электролиз воды в лаборатории.'), -- можно посмотреть
(3, 2, 'Удалённая услуга для демонстрации логического удаления.'), -- связь с удаленной
(3, 5, 'Ещё одна удалённая услуга для демонстрации.'); -- связь с удаленной

