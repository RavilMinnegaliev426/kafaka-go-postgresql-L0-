### Для запуска нужно:
PostgreSQL - запустить на localhost:5432
Kafka - запустить на localhost:9092 с топиком "orders"
Создать .env файл с настройками БД (заблокирован для редактирования)
Запустить приложение: ./l0.exe

### Настройки по умолчанию:
Сервер: :8081
Kafka: localhost:9092, топик orders, группа l0-consumer
БД: нужно настроить в .env файле


### Добавление данных в базу данных (POST)
Добавление данных в БД на основе Model.json:
    curl.exe -X POST http://localhost:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"