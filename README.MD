# L0 Microservice

Микросервис для обработки заказов с PostgreSQL, Kafka и кэшированием.

## Требования

- Go 1.24+
- PostgreSQL (localhost:5432)
- Kafka (localhost:9092)
- DBeaver (для управления БД)

## Установка и запуск

### 1. Настройка PostgreSQL
```sql
-- Создайте базу данных и таблицы через DBeaver
-- Используйте SQL скрипт из create_tables.sql
```

### 2. Настройка Kafka
```bash
# Запустите Kafka на localhost:9092
# Создайте топик "orders"
```

### 3. Создание .env файла
Создайте файл `.env` в корне проекта:
```
DATABASE_URL=postgres://postgres:password@localhost:5432/postgres?sslmode=disable
```

### 4. Запуск приложения
```bash
# Компиляция
go build -o l0.exe ./cmd

# Запуск
./l0.exe
```

## API Endpoints

### GET /order/{order_uid}
Получить заказ по ID
- Сначала проверяет кэш
- При первом запросе загружает из БД (НЕ добавляет в кэш)
- При втором запросе добавляет в кэш

### POST /order
Создать новый заказ
- Принимает JSON заказа
- Сохраняет в БД
- НЕ добавляет в кэш (только при втором GET запросе)

### GET /
Веб-интерфейс для поиска заказов

## Особенности

- **Кэширование**: Заказы кэшируются только при втором запросе GET
- **Транзакции**: Все операции с БД выполняются в транзакциях
- **Kafka**: Автоматически обрабатывает новые заказы из топика "orders"
- **Graceful shutdown**: Корректно завершает работу при получении сигналов

## Тестирование

### Добавление тестового заказа
```bash
curl.exe -X POST http://localhost:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"
```

### Поиск заказа
```bash
curl http://localhost:8081/order/b563feb7b2b84b6test
```

### Веб-интерфейс
Откройте http://localhost:8081 в браузере