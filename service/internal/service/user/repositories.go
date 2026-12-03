package user

import userrepo "github.com/james730922/wallet/service/internal/repository/user"

var repositories *userrepo.Repositories

func initRepositories() { repositories = userrepo.New() }
