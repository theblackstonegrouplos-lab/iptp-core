package shared

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotFound   = errors.New("account not found")
)

// GetBalance retrieves the balance securely avoiding ignored errors.
func GetBalance(r *redis.Client, bic string) (int, error) {
	val, err := r.Get(Ctx, "bal:"+bic).Int()
	if err == redis.Nil {
		return 0, ErrAccountNotFound
	}
	return val, err
}

// Debit atomically decrements the balance but prevents it from going negative.
// Utilizing Lua scripting to ensure operations run atomically on Redis natively.
func Debit(r *redis.Client, bic string, amt int) error {
	if amt <= 0 {
		return errors.New("debit amount must be positive")
	}

	script := `
		local current = redis.call("GET", KEYS[1])
		if not current then
			return -2 -- Account not found
		end
		if tonumber(current) < tonumber(ARGV[1]) then
			return -1 -- Insufficient funds
		end
		redis.call("DECRBY", KEYS[1], ARGV[1])
		return 1 -- Success
	`
	res, err := r.Eval(Ctx, script, []string{"bal:" + bic}, amt).Int()
	if err != nil {
		return fmt.Errorf("debit tx failed: %w", err)
	}

	if res == -2 {
		return ErrAccountNotFound
	}
	if res == -1 {
		return ErrInsufficientFunds
	}
	return nil
}

// Credit atomically increments the balance.
func Credit(r *redis.Client, bic string, amt int) error {
	if amt <= 0 {
		return errors.New("credit amount must be positive")
	}
	
	// Ensure the account actually exists before crediting
	exists, err := r.Exists(Ctx, "bal:"+bic).Result()
	if err != nil {
		return err
	}
	if exists == 0 {
		return ErrAccountNotFound
	}

	return r.IncrBy(Ctx, "bal:"+bic, int64(amt)).Err()
}
