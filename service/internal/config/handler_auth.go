package config

type AuthHandler struct {
	LoginMember LoginMemberHandler `yaml:"login_member"`
}
