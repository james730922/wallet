package auth

import (
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/config"
	authrepo "github.com/james730922/wallet/service/internal/repository/auth"
	"github.com/james730922/wallet/service/internal/service/user"
	"github.com/james730922/wallet/service/internal/utils/password"
)

var (
	packet authSet
)

var (
	once sync.Once
	self *auth
)

func NewAuth(set authSet) authOut {
	once.Do(func() {
		packet = set
		password.SetMaxConcurrentArgon2(config.LoginMember().GetLoginMaxConcurrentHashes())
		guard := newLoginGuard(set.Redis)
		registrationGuard := newRegistrationGuard(set.Redis)

		self = &auth{
			authOut: authOut{
				Token:       newToken(),
				LoginMember: newLoginMember(),
			},
			memberRepository:  authrepo.NewMemberRepository(),
			loginGuard:        guard,
			registrationGuard: registrationGuard,
		}

	})

	return self.authOut
}

type authSet struct {
	dig.In

	DB     *gorm.DB
	Member user.IMemberCommon
	Redis  *redis.Client
}

type auth struct {
	authOut
	memberRepository  authrepo.MemberRepository
	loginGuard        *loginGuard
	registrationGuard *registrationGuard
}

type authOut struct {
	dig.Out

	Token       IToken
	LoginMember ILoginMember
}
