package deposit

import (
	"context"
	"fmt"
	"time"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
)

const depositDedupeTTL = 30 * time.Second

const releaseDepositClaimScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0`

func newDepositCache() iDepositCache {
	return &depositCacheUseCase{}
}

type iDepositCache interface {
	claimDepositWithSameMemberAndAmount(ctx context.Context, cond *entity.Deposit, owner string) (bool, error)
	releaseDepositWithSameMemberAndAmount(cond *entity.Deposit, owner string)
}

type depositCacheUseCase struct{}

func (dc *depositCacheUseCase) claimDepositWithSameMemberAndAmount(ctx context.Context, cond *entity.Deposit, owner string) (bool, error) {
	return packet.Redis.SetNX(ctx, depositDedupeKey(cond), owner, depositDedupeTTL).Result()
}

func (dc *depositCacheUseCase) releaseDepositWithSameMemberAndAmount(cond *entity.Deposit, owner string) {
	// Cleanup must still run when the request has been canceled, but is bounded.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := packet.Redis.Eval(ctx,
		releaseDepositClaimScript,
		[]string{depositDedupeKey(cond)},
		owner,
	).Err(); err != nil {
		logger.ApLog().Warnf("release deposit dedupe claim failed: memberID=%d err=%v", cond.MemberID, err)
	}
}

func depositDedupeKey(cond *entity.Deposit) string {
	return fmt.Sprintf("deposit:dedupe:%d:%s", cond.MemberID, cond.Amount.StringFixed(2))
}
