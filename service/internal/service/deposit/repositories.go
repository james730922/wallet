package deposit

import depositrepo "github.com/james730922/wallet/service/internal/repository/deposit"

var repositories *depositrepo.Repositories

func initRepositories() { repositories = depositrepo.New() }
