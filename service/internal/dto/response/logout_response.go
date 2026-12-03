package response

import (
	"github.com/james730922/wallet/service/internal/dto/enums"
)

type LogoutResponse struct {
	Status enums.LogoutStatus `json:"status,omitempty"`
}
