//go:build api_blackbox

package api_test

import (
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	apirequest "github.com/james730922/wallet/service/internal/dto/request"
	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

func TestDepositOrderBoundaries(t *testing.T) {
	client := newAPIClient()
	token := client.login(t)
	account := firstDepositAccount(t, client, token)

	cases := []struct {
		name   string
		amount float64
		payee  string
	}{
		{name: "zero", amount: 0, payee: "測試入款人"},
		{name: "negative", amount: -1, payee: "測試入款人"},
		{name: "decimal", amount: account.Min + 0.5, payee: "測試入款人"},
		{name: "below minimum", amount: account.Min - 1, payee: "測試入款人"},
		{name: "above maximum", amount: account.Max + 1, payee: "測試入款人"},
		{name: "blank bank pay name", amount: account.Min, payee: "   "},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			result := client.call(t, http.MethodPost, "/api/deposit/order", token, &apirequest.DepositOrderRequest{
				AccountId: account.Id,
				Amount:    testCase.amount,
				PayName:   testCase.payee,
			}, &apiresponse.DepositOrderResponse{})
			assertAPIError(t, result, http.StatusBadRequest)
		})
	}
}

func TestDepositOrderConcurrentIdempotency(t *testing.T) {
	client := newAPIClient()
	requireMutating(t, client)

	registration := uniqueRegistration()
	registered := &apiresponse.RegistrationResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/registration", "", registration, registered), http.StatusOK)
	account := firstDepositAccount(t, client, registered.Token)
	amount := account.Min + float64(time.Now().UnixNano()%1000)
	if amount > account.Max {
		amount = account.Min
	}

	const concurrency = 8
	start := make(chan struct{})
	type concurrentResult struct {
		response apiResponse
		err      error
	}
	results := make(chan concurrentResult, concurrency)
	var wait sync.WaitGroup
	for index := 0; index < concurrency; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			response, err := client.execute(http.MethodPost, "/api/deposit/order", registered.Token, &apirequest.DepositOrderRequest{
				AccountId: account.Id,
				Amount:    amount,
				PayName:   "並發測試會員",
			})
			results <- concurrentResult{response: response, err: err}
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	successes := 0
	for concurrent := range results {
		if concurrent.err != nil {
			t.Fatalf("concurrent deposit request failed: %v", concurrent.err)
		}
		result := concurrent.response
		switch result.status {
		case http.StatusOK:
			successes++
		case http.StatusBadRequest:
			if result.apiError == nil {
				t.Fatal("duplicate deposit rejection did not return a JSON error")
			}
		default:
			t.Fatalf("concurrent deposit returned status=%d error=%#v", result.status, result.apiError)
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent identical deposit successes=%d, want exactly 1", successes)
	}

	list := &apiresponse.DepositListResponse{}
	path := "/api/deposit?page_index=1&page_size=25&status=-1"
	assertStatus(t, client.call(t, http.MethodGet, path, registered.Token, nil, list), http.StatusOK)
	matches := 0
	for _, deposit := range list.Data {
		if deposit.Amount == amount {
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("deposit list contains %d orders with amount %s, want 1", matches, strconv.FormatFloat(amount, 'f', -1, 64))
	}
}

func firstDepositAccount(t *testing.T, client *apiClient, token string) *apiresponse.DepositAccount {
	t.Helper()
	methods := &apiresponse.DepositMethodResponse{}
	assertStatus(t, client.call(t, http.MethodGet, "/api/deposit/methods", token, nil, methods), http.StatusOK)
	for _, item := range methods.Items {
		if len(item.Accounts) > 0 {
			return item.Accounts[0]
		}
	}
	t.Fatal("no deposit account returned by /api/deposit/methods")
	return nil
}
