package transaction

import transactionrepo "github.com/james730922/wallet/service/internal/repository/transaction"

var repositories *transactionrepo.Repositories

func initRepositories() { repositories = transactionrepo.New() }
