package simplifymemberid

import simplifymemberidrepo "github.com/james730922/wallet/service/internal/repository/simplifymemberid"

var repositories *simplifymemberidrepo.Repositories

func initRepositories() { repositories = simplifymemberidrepo.New() }
