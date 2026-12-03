package scanpay

import scanpayrepo "github.com/james730922/wallet/service/internal/repository/scanpay"

var repositories *scanpayrepo.Repositories

func initRepositories() { repositories = scanpayrepo.New() }
