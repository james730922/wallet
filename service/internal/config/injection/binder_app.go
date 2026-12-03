package injection

import (
	"go.uber.org/dig"

	"github.com/james730922/wallet/service/internal/app"
)

func provideApp(binder *dig.Container) {
	if err := binder.Provide(app.NewApiServe); err != nil {
		panic(err)
	}
}
