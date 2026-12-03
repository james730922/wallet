package simplifymemberid

func New() *Repositories {
	return &Repositories{
		ISimplifyMemberID: newSimplifyMemberIDRepository(),
	}
}

type Repositories struct {
	ISimplifyMemberID SimplifyMemberIDRepository
}
