-- МИГРАЦИЯ: Создание таблиц для Лабораторной 4
-- Выполнить ДО fill_db.sql!

BEGIN;

-- 1) ТАБЛИЦА USERS
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    moderator BOOLEAN NOT NULL DEFAULT FALSE
);

-- 2) ТАБЛИЦА ELECTROLYSIS
CREATE TABLE IF NOT EXISTS electrolysis (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    text TEXT NOT NULL,
    image_url VARCHAR(255),
    status BOOLEAN NOT NULL DEFAULT TRUE,
    base_time INT,
    base_voltage FLOAT8,
    material_coefficient FLOAT8
);

-- 3) ТАБЛИЦА ORDERS
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    status INT NOT NULL DEFAULT 1,
    creation_date TIMESTAMP NOT NULL DEFAULT NOW(),
    formation_date TIMESTAMP,
    completion_date TIMESTAMP,
    creator_id INT NOT NULL,
    moderator_id INT,
    email VARCHAR(255),
    charge INT,
    temperature FLOAT8,
    electrolysis_time INT,
    voltage FLOAT8,
    acidic_solution BOOLEAN,
    stirring BOOLEAN,
    electrode_distance FLOAT8,
    calculated_value FLOAT8,
    FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (moderator_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 4) ТАБЛИЦА ORDER_TO_ELECTR
CREATE TABLE IF NOT EXISTS order_to_electr (
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL,
    electrolysis_id INT NOT NULL,
    description TEXT,
    quantity INT,
    sort_order INT,
    is_primary BOOLEAN,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
    FOREIGN KEY (electrolysis_id) REFERENCES electrolysis(id) ON DELETE CASCADE,
    UNIQUE(order_id, electrolysis_id)
);

-- 5) ИНДЕКСЫ
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_orders_creator ON orders(creator_id);
CREATE INDEX IF NOT EXISTS idx_orders_moderator ON orders(moderator_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_order_to_electr_order ON order_to_electr(order_id);
CREATE INDEX IF NOT EXISTS idx_order_to_electr_electr ON order_to_electr(electrolysis_id);

COMMIT;