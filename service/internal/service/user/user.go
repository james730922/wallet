package user

import (
	"sync"

	"github.com/bwmarrin/snowflake"
	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/service/simplifymemberid"
	"github.com/james730922/wallet/service/internal/service/wallet"
)

var (
	packet userSet
)

var (
	once sync.Once
	self *user
)

func NewUser(set userSet) user {
	once.Do(func() {
		packet = set

		initRepositories()
		self = &user{
			Member:      newMemberCommon(),
			MemberLevel: newMemberLevelCommon(),
		}
	})

	return *self
}

type userSet struct {
	dig.In

	DB               *gorm.DB
	Node             *snowflake.Node
	Wallet           wallet.IGeneral
	SimplifyMemberID simplifymemberid.ISimplifyMemberID
}

type user struct {
	dig.Out

	Member      IMemberCommon
	MemberLevel IMemberLevelCommon
}
