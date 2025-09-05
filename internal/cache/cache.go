package cache

import (
	"context"
	"l0/internal/model"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderCache struct {
	orders map[string]*model.Order
	mutex  sync.RWMutex
	pool   *pgxpool.Pool
}

// NewOrderCache создаёт новый кэш заказов
func NewOrderCache(pool *pgxpool.Pool) *OrderCache {
	return &OrderCache{
		orders: make(map[string]*model.Order),
		pool:   pool,
	}
}

// GetOrder получает заказ из кэша по order_uid
func (c *OrderCache) GetOrder(orderUID string) (*model.Order, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	order, exists := c.orders[orderUID]
	// Проверяем, что это не просто отметка о запросе, а полные данные
	if exists && order.TrackNumber != "" {
		return order, true
	}
	return nil, false
}

// SetOrder добавляет заказ в кэш
func (c *OrderCache) SetOrder(order *model.Order) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.orders[order.OrderUID] = order
	log.Printf("Заказ %s добавлен в кэш", order.OrderUID)
}

// HasBeenRequested проверяет, был ли уже запрос этого заказа
func (c *OrderCache) HasBeenRequested(orderUID string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	_, exists := c.orders[orderUID]
	return exists
}

// MarkAsRequested отмечает, что заказ уже запрашивался
func (c *OrderCache) MarkAsRequested(orderUID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Создаём пустую структуру, чтобы отметить, что заказ запрашивался
	c.orders[orderUID] = &model.Order{OrderUID: orderUID}
}

// LoadFromDB загружает все заказы из базы данных в кэш
func (c *OrderCache) LoadFromDB(ctx context.Context) error {
	log.Println("Загрузка заказов из БД в кэш...")

	// Получаем все order_uid из таблицы orders
	rows, err := c.pool.Query(ctx, "SELECT order_uid FROM orders")
	if err != nil {
		return err
	}
	defer rows.Close()

	var orderUIDs []string
	for rows.Next() {
		var orderUID string
		if err := rows.Scan(&orderUID); err != nil {
			log.Printf("Ошибка при сканировании order_uid: %v", err)
			continue
		}
		orderUIDs = append(orderUIDs, orderUID)
	}

	// Загружаем каждый заказ в кэш
	for _, orderUID := range orderUIDs {
		order, err := getOrderFromDB(ctx, c.pool, orderUID)
		if err != nil {
			log.Printf("Ошибка при загрузке заказа %s: %v", orderUID, err)
			continue
		}
		c.SetOrder(order)
	}

	log.Printf("Кэш загружен: %d заказов", len(c.orders))
	return nil
}

// getOrderFromDB получает заказ из БД (копия функции из db/order.go)
func getOrderFromDB(ctx context.Context, pool *pgxpool.Pool, orderUID string) (*model.Order, error) {
	var order model.Order

	err := pool.QueryRow(ctx, `
        SELECT order_uid, track_number, entry, locale, internal_signature, customer_id,
               delivery_service, shardkey, sm_id, date_created, oof_shard
        FROM orders WHERE order_uid = $1
    `, orderUID).Scan(
		&order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale, &order.InternalSignature,
		&order.CustomerID, &order.DeliveryService, &order.ShardKey, &order.SmID, &order.DateCreated, &order.OofShard,
	)
	if err != nil {
		return nil, err
	}

	err = pool.QueryRow(ctx, `
        SELECT order_uid, name, phone, zip, city, address, region, email
        FROM delivery WHERE order_uid = $1
    `, orderUID).Scan(
		&order.Delivery.OrderUID, &order.Delivery.Name, &order.Delivery.Phone, &order.Delivery.Zip,
		&order.Delivery.City, &order.Delivery.Address, &order.Delivery.Region, &order.Delivery.Email,
	)
	if err != nil {
		return nil, err
	}

	err = pool.QueryRow(ctx, `
        SELECT order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee
        FROM payment WHERE order_uid = $1
    `, orderUID).Scan(
		&order.Payment.OrderUID, &order.Payment.Transaction, &order.Payment.RequestID, &order.Payment.Currency,
		&order.Payment.Provider, &order.Payment.Amount, &order.Payment.PaymentDT, &order.Payment.Bank,
		&order.Payment.DeliveryCost, &order.Payment.GoodsTotal, &order.Payment.CustomFee,
	)
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx, `
        SELECT id, order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
        FROM items WHERE order_uid = $1
    `, orderUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.Item
		err := rows.Scan(
			&item.ID, &item.OrderUID, &item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid, &item.Name,
			&item.Sale, &item.Size, &item.TotalPrice, &item.NmID, &item.Brand, &item.Status,
		)
		if err != nil {
			return nil, err
		}
		order.Items = append(order.Items, item)
	}

	return &order, nil
}
