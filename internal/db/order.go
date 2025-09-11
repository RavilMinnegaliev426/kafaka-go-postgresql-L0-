package db

import (
	"context"
	"encoding/json"
	"l0/internal/model"
	"log"

	"github.com/jackc/pgx/v5"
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

// SaveOrder сохраняет заказ и связанные сущности в транзакции
func SaveOrder(ctx context.Context, pool *pgxpool.Pool, order *model.Order) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// подготовим JSON для колонки data
	orderJSON, err := json.Marshal(order)
	if err != nil {
		return err
	}

	// orders upsert
	_, err = tx.Exec(ctx, `
		INSERT INTO orders (
			order_uid, track_number, entry, locale, internal_signature, customer_id,
			delivery_service, shardkey, sm_id, date_created, oof_shard, data
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (order_uid) DO UPDATE SET
			track_number=EXCLUDED.track_number,
			entry=EXCLUDED.entry,
			locale=EXCLUDED.locale,
			internal_signature=EXCLUDED.internal_signature,
			customer_id=EXCLUDED.customer_id,
			delivery_service=EXCLUDED.delivery_service,
			shardkey=EXCLUDED.shardkey,
			sm_id=EXCLUDED.sm_id,
			date_created=EXCLUDED.date_created,
			oof_shard=EXCLUDED.oof_shard,
			data=EXCLUDED.data
	`, order.OrderUID, order.TrackNumber, order.Entry, order.Locale, order.InternalSignature, order.CustomerID,
		order.DeliveryService, order.ShardKey, order.SmID, order.DateCreated, order.OofShard, orderJSON)
	if err != nil {
		return err
	}

	// delivery upsert
	_, err = tx.Exec(ctx, `
		INSERT INTO delivery (
			order_uid, name, phone, zip, city, address, region, email
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (order_uid) DO UPDATE SET
			name=EXCLUDED.name,
			phone=EXCLUDED.phone,
			zip=EXCLUDED.zip,
			city=EXCLUDED.city,
			address=EXCLUDED.address,
			region=EXCLUDED.region,
			email=EXCLUDED.email
	`, order.OrderUID, order.Delivery.Name, order.Delivery.Phone, order.Delivery.Zip, order.Delivery.City,
		order.Delivery.Address, order.Delivery.Region, order.Delivery.Email)
	if err != nil {
		return err
	}

	// payment upsert
	_, err = tx.Exec(ctx, `
		INSERT INTO payment (
			order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (order_uid) DO UPDATE SET
			transaction=EXCLUDED.transaction,
			request_id=EXCLUDED.request_id,
			currency=EXCLUDED.currency,
			provider=EXCLUDED.provider,
			amount=EXCLUDED.amount,
			payment_dt=EXCLUDED.payment_dt,
			bank=EXCLUDED.bank,
			delivery_cost=EXCLUDED.delivery_cost,
			goods_total=EXCLUDED.goods_total,
			custom_fee=EXCLUDED.custom_fee
	`, order.OrderUID, order.Payment.Transaction, order.Payment.RequestID, order.Payment.Currency, order.Payment.Provider,
		order.Payment.Amount, order.Payment.PaymentDT, order.Payment.Bank, order.Payment.DeliveryCost, order.Payment.GoodsTotal, order.Payment.CustomFee)
	if err != nil {
		return err
	}

	// items refresh: delete then insert
	_, err = tx.Exec(ctx, `DELETE FROM items WHERE order_uid = $1`, order.OrderUID)
	if err != nil {
		return err
	}
	for _, it := range order.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO items (
				order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		`, order.OrderUID, it.ChrtID, it.TrackNumber, it.Price, it.Rid, it.Name, it.Sale, it.Size, it.TotalPrice, it.NmID, it.Brand, it.Status)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
