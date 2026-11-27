package taxrates

import (
	"errors"

	"github.com/nodemode-ai/formledger/internal/money"
)

const MaxRateBP = 10000

var ErrRateRange = errors.New("taxrates: the rate must be 0 to 10000 basis points")

func Compute(subtotal int64, rateBP int64) (int64, error) {
	if rateBP < 0 || rateBP > MaxRateBP {
		return 0, ErrRateRange
	}
	return money.MulRate(subtotal, rateBP, 10000, money.HalfUp)
}
