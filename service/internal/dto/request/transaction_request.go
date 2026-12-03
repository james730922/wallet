package request

import (
	"github.com/james730922/wallet/service/internal/dto/enums"
)

type TransactionRequest struct {
	Paging *PagingRequest             `json:"paging,omitempty"`
	Class  enums.TransactionClassType `json:"class,omitempty" form:"class"`
}
