# L0 Microservice

Микросервис для обработки заказов с PostgreSQL, Kafka и кэшированием.


## 🚀 Быстрый запуск (Docker)

### Пошаговая инструкция:

1. **Убедитесь, что Docker установлен**
   ```bash
   docker --version
   docker-compose --version
   ```

2. **Запустите все сервисы**
   ```bash
   docker-compose up --build -d
   ```

3. **Проверьте, что все работает**
   ```bash
   docker-compose ps
   ```
   Все контейнеры должны быть в статусе "Up" и "healthy"

4. **Откройте приложение в браузере**
   - Веб-интерфейс: http://localhost:8081

5. **Протестируйте API**
   ```bash
   # Получить тестовый заказ
   curl http://localhost:8081/order/b563feb7b2b84b6test
   
   # Создать новый заказ
   curl -X POST http://localhost:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"
   ```

6. **Остановите сервисы (когда закончите)**
   ```bash
   docker-compose down
   ```

### Что запускается:
- **PostgreSQL** (порт 5432) - база данных
- **Kafka** (порт 9092) - брокер сообщений  
- **Zookeeper** (порт 2181) - координатор Kafka
- **Go приложение** (порт 8081) - ваш микросервис

### Доступные сервисы:
- 🌐 **Веб-интерфейс**: http://localhost:8081
- 📊 **PostgreSQL**: localhost:5432
- 📨 **Kafka**: localhost:9092

## 📋 Требования для Docker

- Docker Desktop для Windows
- Docker Compose (включен в Docker Desktop)

## 🔧 Ручная установка (без Docker)

### Требования
- Go 1.24+
- PostgreSQL (localhost:5432)
- Kafka (localhost:9092)
- DBeaver (для управления БД)

### 1. Настройка PostgreSQL
```sql
-- Создайте базу данных и таблицы через DBeaver
-- Используйте SQL скрипт из init.sql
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
KAFKA_BROKER=localhost:9092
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

## 🧪 Тестирование

### Через Docker (рекомендуется)
После запуска `.\start.ps1`:

```bash
# Добавление тестового заказа
curl.exe -X POST http://localhost:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"

# Поиск заказа
curl http://localhost:8081/order/b563feb7b2b84b6test

# Веб-интерфейс
# Откройте http://localhost:8081 в браузере
```

### Тестовые данные
В базе данных уже есть тестовые заказы:
- `b563feb7b2b84b6test`
- `1111` 
- `sadfsd`

### Просмотр логов
```bash
# Логи приложения
docker-compose logs -f app

# Логи всех сервисов
docker-compose logs -f

# Логи конкретного сервиса
docker-compose logs -f postgres
docker-compose logs -f kafka
```

### Часто используемые команды

```bash
# Просмотр статуса всех сервисов
docker-compose ps

# Просмотр логов приложения
docker-compose logs -f app

# Просмотр логов всех сервисов
docker-compose logs -f

# Перезапуск только приложения
docker-compose restart app

# Перезапуск всех сервисов
docker-compose restart

# Остановка всех сервисов
docker-compose down

# Остановка с удалением данных (ОСТОРОЖНО!)
docker-compose down -v

# Пересборка и запуск
docker-compose up --build -d

# Выполнение команд в контейнере
docker-compose exec app sh
docker-compose exec postgres psql -U postgres -d postgres
```