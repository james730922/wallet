package wallet

import walletrepo "github.com/james730922/wallet/service/internal/repository/wallet"

var repositories *walletrepo.Repositories

func initRepositories() { repositories = walletrepo.New() }
