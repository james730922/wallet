//go:build api_blackbox

package api_test

import (
	"net/http"
	"strconv"
	"testing"

	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

func TestCatalogAndListFunctions(t *testing.T) {
	client := newAPIClient()
	token := client.login(t)

	t.Run("banks", func(t *testing.T) {
		response := &apiresponse.BankListResponse{}
		assertStatus(t, client.call(t, http.MethodGet, "/api/banks", token, nil, response), http.StatusOK)
		if len(response.Data) == 0 || response.Data[0].Code == "" {
			t.Fatalf("demo bank fixture missing: %#v", response.Data)
		}
	})

	t.Run("deposit methods", func(t *testing.T) {
		response := &apiresponse.DepositMethodResponse{}
		assertStatus(t, client.call(t, http.MethodGet, "/api/deposit/methods", token, nil, response), http.StatusOK)
		if len(response.Methods) == 0 || len(response.Items) == 0 || len(response.Items[0].Accounts) == 0 {
			t.Fatalf("demo deposit method fixture missing: %#v", response)
		}
		account := response.Items[0].Accounts[0]
		if account.Min <= 0 || account.Max < account.Min {
			t.Fatalf("invalid account boundaries: min=%v max=%v", account.Min, account.Max)
		}
	})

	t.Run("deposit paging and all-status filter", func(t *testing.T) {
		response := &apiresponse.DepositListResponse{}
		path := "/api/deposit?page_index=1&page_size=1&status=-1"
		assertStatus(t, client.call(t, http.MethodGet, path, token, nil, response), http.StatusOK)
		if response.Paging == nil || response.Paging.PageIndex != 1 || response.Paging.PageSize != 1 {
			t.Fatalf("deposit paging=%#v, want index=1 size=1", response.Paging)
		}
	})

	t.Run("transaction classes and paging", func(t *testing.T) {
		for _, class := range []int{0, 3, 4} {
			response := &apiresponse.TransactionListResponse{}
			path := "/api/transaction?page_index=1&page_size=1&class=" + strconv.Itoa(class)
			assertStatus(t, client.call(t, http.MethodGet, path, token, nil, response), http.StatusOK)
			if response.Paging == nil || response.Paging.PageSize != 1 {
				t.Fatalf("transaction class=%d paging=%#v, want size=1", class, response.Paging)
			}
		}
	})

	t.Run("invalid transaction detail identifier", func(t *testing.T) {
		result := client.call(t, http.MethodGet, "/api/transaction/detail/not-a-number", token, nil, &apiresponse.TransactionDetailResponse{})
		assertAPIError(t, result, http.StatusBadRequest)
	})
}
