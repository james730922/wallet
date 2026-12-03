package user

func New() *Repositories {
	return &Repositories{
		Member:      newMemberRepository(),
		MemberLevel: newMemberLevelRepository(),
	}
}

type Repositories struct {
	Member      MemberRepository
	MemberLevel MemberLevelRepository
}
