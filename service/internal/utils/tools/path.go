package tools

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/james730922/wallet/service/internal/infrastructure/logger"
)

func InitRootFolder(path string) {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(filename), path)
	err := os.Chdir(dir)
	if err != nil {
		logger.ApLog().Error(err)
	}
}
