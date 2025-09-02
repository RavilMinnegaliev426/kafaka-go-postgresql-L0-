package db

import (
	"context"
	"l0/internal/model"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetOrderByUID(ctx context.Context, pool *pgxpool.Pool, orderUID string) (*model.Order, error) {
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
		log.Printf("Ошибка при получении заказа: %v", err)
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
		log.Printf("Ошибка при получении delivery: %v", err)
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
		log.Printf("Ошибка при получении payment: %v", err)
		return nil, err
	}

	rows, err := pool.Query(ctx, `
        SELECT id, order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
        FROM items WHERE order_uid = $1
    `, orderUID)
	if err != nil {
		log.Printf("Ошибка при получении items: %v", err)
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
			log.Printf("Ошибка при сканировании item: %v", err)
			return nil, err
		}
		order.Items = append(order.Items, item)
	}

	return &order, nil
}
