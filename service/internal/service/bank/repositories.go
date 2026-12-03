package bank

import bankrepo "github.com/james730922/wallet/service/internal/repository/bank"

var repositories *bankrepo.Repositories

func initRepositories() { repositories = bankrepo.New() }
