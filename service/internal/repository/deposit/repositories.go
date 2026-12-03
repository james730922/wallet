package deposit

func New() *Repositories {
	return &Repositories{
		Common:            newCommonRepository(),
		Member:            newMemberRepository(),
		Account:           newAccountRepository(),
		Bonus:             newBonusRepository(),
		Config:            newDepositConfigRepository(),
		ConfigMember:      newDepositConfigMemberRepository(),
		ConfigMemberLevel: newDepositConfigMemberLevelRepository(),
	}
}

type Repositories struct {
	Common            CommonRepository
	Member            MemberRepository
	Account           AccountRepository
	Bonus             BonusRepository
	Config            DepositConfigRepository
	ConfigMember      DepositConfigMemberRepository
	ConfigMemberLevel DepositConfigMemberLevelRepository
}
