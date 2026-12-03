package observability

import (
	"context"

	"github.com/james730922/wallet/service/internal/config"
)

func contextWithReadinessTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), config.Observability().GetReadinessTimeout())
}
