-- Создание таблицы заказов
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    order_uid VARCHAR(255) UNIQUE NOT NULL,
    track_number VARCHAR(255),
    entry VARCHAR(255),
    locale VARCHAR(10),
    internal_signature VARCHAR(255),
    customer_id VARCHAR(255),
    delivery_service VARCHAR(255),
    shardkey VARCHAR(255),
    sm_id INTEGER,
    date_created TIMESTAMP,
    oof_shard VARCHAR(255),
    data JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создание таблицы доставки
CREATE TABLE IF NOT EXISTS delivery (
    id SERIAL PRIMARY KEY,
    order_uid VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    phone VARCHAR(255),
    zip VARCHAR(255),
    city VARCHAR(255),
    address VARCHAR(255),
    region VARCHAR(255),
    email VARCHAR(255),
    FOREIGN KEY (order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Создание таблицы платежей
CREATE TABLE IF NOT EXISTS payment (
    id SERIAL PRIMARY KEY,
    order_uid VARCHAR(255) NOT NULL,
    transaction VARCHAR(255),
    request_id VARCHAR(255),
    currency VARCHAR(10),
    provider VARCHAR(255),
    amount INTEGER,
    payment_dt BIGINT,
    bank VARCHAR(255),
    delivery_cost INTEGER,
    goods_total INTEGER,
    custom_fee INTEGER,
    FOREIGN KEY (order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Создание таблицы товаров
CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    order_uid VARCHAR(255) NOT NULL,
    chrt_id INTEGER,
    track_number VARCHAR(255),
    price INTEGER,
    rid VARCHAR(255),
    name VARCHAR(255),
    sale INTEGER,
    size VARCHAR(255),
    total_price INTEGER,
    nm_id INTEGER,
    brand VARCHAR(255),
    status INTEGER,
    FOREIGN KEY (order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Создание индексов
CREATE INDEX IF NOT EXISTS idx_orders_order_uid ON orders(order_uid);
CREATE INDEX IF NOT EXISTS idx_delivery_order_uid ON delivery(order_uid);
CREATE INDEX IF NOT EXISTS idx_payment_order_uid ON payment(order_uid);
CREATE INDEX IF NOT EXISTS idx_items_order_uid ON items(order_uid);

-- Уникальные индексы для UPSERT по order_uid в delivery и payment
CREATE UNIQUE INDEX IF NOT EXISTS delivery_order_uid_unique ON delivery(order_uid);
CREATE UNIQUE INDEX IF NOT EXISTS payment_order_uid_unique ON payment(order_uid);

-- Вставка тестовых данных
INSERT INTO orders (order_uid, track_number, entry, locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard, data) VALUES 
('b563feb7b2b84b6test', 'WBILMTESTTRACK', 'WBIL', 'en', '', 'test', 'meest', '9', 99, '2021-11-26T06:22:19Z', '1', '{"order_uid": "b563feb7b2b84b6test", "track_number": "WBILMTESTTRACK", "entry": "WBIL", "delivery": {"name": "Test Testov", "phone": "+9720000000", "zip": "2639809", "city": "Kiryat Mozkin", "address": "Ploshad Mira 15", "region": "Kraiot", "email": "test@gmail.com"}, "payment": {"transaction": "b563feb7b2b84b6test", "request_id": "", "currency": "USD", "provider": "wbpay", "amount": 1817, "payment_dt": 1637907727, "bank": "alpha", "delivery_cost": 1500, "goods_total": 317, "custom_fee": 0}, "items": [{"chrt_id": 9934930, "track_number": "WBILMTESTTRACK", "price": 453, "rid": "ab4219087a764ae0btest", "name": "Mascaras", "sale": 30, "size": "0", "total_price": 317, "nm_id": 2389212, "brand": "Vivienne Sabo", "status": 202}], "locale": "en", "internal_signature": "", "customer_id": "test", "delivery_service": "meest", "shardkey": "9", "sm_id": 99, "date_created": "2021-11-26T06:22:19Z", "oof_shard": "1"}'::jsonb),
('1111', 'TEST1111', 'TEST', 'en', '', 'test1111', 'test', '1', 1, '2021-11-26T06:22:19Z', '1', '{"order_uid": "1111", "track_number": "TEST1111", "entry": "TEST", "delivery": {"name": "Test User", "phone": "+1234567890", "zip": "12345", "city": "Test City", "address": "Test Address 1", "region": "Test Region", "email": "test@example.com"}, "payment": {"transaction": "1111", "request_id": "", "currency": "USD", "provider": "testpay", "amount": 100, "payment_dt": 1637907727, "bank": "test", "delivery_cost": 10, "goods_total": 90, "custom_fee": 0}, "items": [{"chrt_id": 1111, "track_number": "TEST1111", "price": 90, "rid": "test1111", "name": "Test Item", "sale": 0, "size": "M", "total_price": 90, "nm_id": 1111, "brand": "Test Brand", "status": 202}], "locale": "en", "internal_signature": "", "customer_id": "test1111", "delivery_service": "test", "shardkey": "1", "sm_id": 1, "date_created": "2021-11-26T06:22:19Z", "oof_shard": "1"}'::jsonb),
('sadfsd', 'TESTSADFSD', 'TEST', 'ru', '', 'testsadfsd', 'test2', '2', 2, '2021-11-26T06:22:19Z', '2', '{"order_uid": "sadfsd", "track_number": "TESTSADFSD", "entry": "TEST", "delivery": {"name": "Test User 2", "phone": "+0987654321", "zip": "54321", "city": "Test City 2", "address": "Test Address 2", "region": "Test Region 2", "email": "test2@example.com"}, "payment": {"transaction": "sadfsd", "request_id": "", "currency": "EUR", "provider": "testpay2", "amount": 200, "payment_dt": 1637907727, "bank": "test2", "delivery_cost": 20, "goods_total": 180, "custom_fee": 0}, "items": [{"chrt_id": 2222, "track_number": "TESTSADFSD", "price": 180, "rid": "testsadfsd", "name": "Test Item 2", "sale": 10, "size": "L", "total_price": 180, "nm_id": 2222, "brand": "Test Brand 2", "status": 202}], "locale": "ru", "internal_signature": "", "customer_id": "testsadfsd", "delivery_service": "test2", "shardkey": "2", "sm_id": 2, "date_created": "2021-11-26T06:22:19Z", "oof_shard": "2"}'::jsonb)
ON CONFLICT (order_uid) DO NOTHING;

-- Вставка данных доставки
INSERT INTO delivery (order_uid, name, phone, zip, city, address, region, email) VALUES 
('b563feb7b2b84b6test', 'Test Testov', '+9720000000', '2639809', 'Kiryat Mozkin', 'Ploshad Mira 15', 'Kraiot', 'test@gmail.com'),
('1111', 'Test User', '+1234567890', '12345', 'Test City', 'Test Address 1', 'Test Region', 'test@example.com'),
('sadfsd', 'Test User 2', '+0987654321', '54321', 'Test City 2', 'Test Address 2', 'Test Region 2', 'test2@example.com')
ON CONFLICT DO NOTHING;

-- Вставка данных платежей
INSERT INTO payment (order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee) VALUES 
('b563feb7b2b84b6test', 'b563feb7b2b84b6test', '', 'USD', 'wbpay', 1817, 1637907727, 'alpha', 1500, 317, 0),
('1111', '1111', '', 'USD', 'testpay', 100, 1637907727, 'test', 10, 90, 0),
('sadfsd', 'sadfsd', '', 'EUR', 'testpay2', 200, 1637907727, 'test2', 20, 180, 0)
ON CONFLICT DO NOTHING;

-- Вставка данных товаров
INSERT INTO items (order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status) VALUES 
('b563feb7b2b84b6test', 9934930, 'WBILMTESTTRACK', 453, 'ab4219087a764ae0btest', 'Mascaras', 30, '0', 317, 2389212, 'Vivienne Sabo', 202),
('1111', 1111, 'TEST1111', 90, 'test1111', 'Test Item', 0, 'M', 90, 1111, 'Test Brand', 202),
('sadfsd', 2222, 'TESTSADFSD', 180, 'testsadfsd', 'Test Item 2', 10, 'L', 180, 2222, 'Test Brand 2', 202)
ON CONFLICT DO NOTHING;

