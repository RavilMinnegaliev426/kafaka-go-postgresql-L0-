Микросервис для обработки заказов с PostgreSQL, Kafka и кэшированием.  

## Быстрый запуск (Docker)  
   1. docker-compose up --build -d  
   2. **Откройте приложение в браузере**  
    - Веб-интерфейс: http://127.0.0.1:8081/
   3. **Протестируйте API**  
    - Получить тестовый заказ  
    - curl http://127.0.0.1:8081/order/b563feb7b2b84b6test  
    - curl http://127.0.0.1:8081/order/1111 // test заказы  
    - curl http://127.0.0.1:8081/order/sadfsd // test заказы  
  
    - Создать новый заказ (bash консоль)  
    - curl -X POST http://127.0.0.1:8081/order/ -H "Content-Type: application/json" --data-binary "@model.json"  
   4. **Посмотреть логи (в том числе kafka)**  
    - docker-compose logs app  
   5. unit тесты на cash и handler  
    - go test ./...   
   6. **Остановите сервисы**  
    - docker-compose down  
  
### Доступные сервисы:  
- **Веб-интерфейс**: http://127.0.0.1:8081/  
- **PostgreSQL**: localhost:5432  
- **Kafka**: localhost:9092  



