# L0 Microservice

Микросервис для обработки заказов с PostgreSQL, Kafka и кэшированием.

## 🚀 Быстрый запуск (Docker)
   1. docker-compose up --build -d
   2. **Откройте приложение в браузере**
   - Веб-интерфейс: http://localhost:8081
   3.**Протестируйте API**
    - Получить тестовый заказ
   curl http://localhost:8081/order/b563feb7b2b84b6test
   
   - Создать новый заказ
   curl -X POST http://localhost:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"

    4. **Остановите сервисы**
   docker-compose down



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
- **Веб-интерфейс**: http://localhost:8081
- **PostgreSQL**: localhost:5432
- **Kafka**: localhost:9092


