package injection

import (
	"go.uber.org/dig"

	"github.com/james730922/wallet/service/internal/controller"
)

func provideController(binder *dig.Container) {
	for _, provider := range []interface{}{controller.NewController} {
		if err := binder.Provide(provider); err != nil {
			panic(err)
		}
	}
}
