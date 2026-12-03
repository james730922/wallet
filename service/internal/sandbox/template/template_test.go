package template

import (
	"context"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	redisCli "github.com/james730922/wallet/service/internal/infrastructure/redis"
	"github.com/james730922/wallet/service/internal/utils/tools"
)

type templateTestApp struct {
	dig.In

	Template ITemplate
}

type exampleTestSuite struct {
	suite.Suite
	app      *templateTestApp
	db       *gorm.DB
	ctx      context.Context
	redisCli *redis.Client
}

func (s *exampleTestSuite) SetupSuite() {
	// Init config
	tools.InitRootFolder("../../../..")

	// Init logger for sandbox.
	logger.TestMock()

	//set unit test local cache
	cache.NewCache()

	// DB connection to local mysql.
	s.db = db.NewGORMMock()
	// ctx
	s.ctx = context.Background()
	// Redis connection to local Redis cluster.
	s.redisCli = redisCli.NewRedisMock()

	// Init Your Provider
	binder := dig.New()
	s.Require().Nil(binder.Provide(NewTemplate))
	s.Require().Nil(binder.Invoke(func(app templateTestApp) {
		s.app = &app
	}))
}

func (s *exampleTestSuite) SetupTest() {
}

func (s *exampleTestSuite) TearDownTest() {
}

func (s *exampleTestSuite) TearDownSuite() {
}

func (s *exampleTestSuite) TestCase1() {
}

func TestTemplate(t *testing.T) {
	if os.Getenv("RUN_DB_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_DB_INTEGRATION_TESTS=1 to run MySQL/Redis integration tests")
	}
	suite.Run(t, &exampleTestSuite{})
}
