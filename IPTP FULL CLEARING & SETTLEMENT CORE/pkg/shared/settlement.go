package shared

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Settle securely transfers funds between two accounts.
// Optimistic locking (WATCH) is used to ensure pure atomicity in Redis.
func Settle(r *redis.Client, from, to string, amt int) error {
	if amt <= 0 {
		return fmt.Errorf("settlement amount must be positive")
	}

	keyFrom := "bal:" + from
	keyTo := "bal:" + to

	err := r.Watch(Ctx, func(tx *redis.Tx) error {
		fromBal, err := tx.Get(Ctx, keyFrom).Int()
		if err != nil {
			if err == redis.Nil {
				return ErrAccountNotFound
			}
			return err
		}

		if fromBal < amt {
			return ErrInsufficientFunds
		}

		_, err = tx.Get(Ctx, keyTo).Result()
		if err != nil {
			if err == redis.Nil {
				return ErrAccountNotFound
			}
			return err
		}

		// Perform atomic transaction execution
		_, err = tx.TxPipelined(Ctx, func(pipe redis.Pipeliner) error {
			pipe.DecrBy(Ctx, keyFrom, int64(amt))
			pipe.IncrBy(Ctx, keyTo, int64(amt))
			return nil
		})

		return err
	}, keyFrom, keyTo)

	if err != nil {
		return fmt.Errorf("settlement tx completely failed/rolled back: %w", err)
	}
	return nil
}
