//go:build api_blackbox

package api_test

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"testing"

	apirequest "github.com/james730922/wallet/service/internal/dto/request"
	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

func TestScanPayValidationFunctions(t *testing.T) {
	client := newAPIClient()
	token := client.login(t)

	t.Run("valid signed QR content", func(t *testing.T) {
		response := &apiresponse.ScanPayScanResponse{}
		result := client.call(t, http.MethodPost, "/api/scan-pay/scan", token, &apirequest.ScanPayScanRequest{
			QrCode: client.config.qrCode,
		}, response)
		assertStatus(t, result, http.StatusOK)
		if response.Id == "" || response.Amount <= 0 || response.ExpiredTime == "" {
			t.Fatalf("invalid scan response: %#v", response)
		}
	})

	t.Run("tampered QR content", func(t *testing.T) {
		tampered := client.config.qrCode[:len(client.config.qrCode)-1] + "x"
		result := client.call(t, http.MethodPost, "/api/scan-pay/scan", token, &apirequest.ScanPayScanRequest{
			QrCode: tampered,
		}, &apiresponse.ScanPayScanResponse{})
		assertAPIError(t, result, http.StatusBadRequest)
	})

	t.Run("decoded QR image above 4 MiB", func(t *testing.T) {
		oversized := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", (4<<20)+1)))
		result := client.call(t, http.MethodPost, "/api/scan-pay/qrcode", token, &apirequest.ScanPayScanRequest{
			QrCode: oversized,
		}, &apiresponse.ScanPayScanResponse{})
		assertAPIError(t, result, http.StatusBadRequest)
	})

	t.Run("amount mismatch does not start payment", func(t *testing.T) {
		scanned := &apiresponse.ScanPayScanResponse{}
		assertStatus(t, client.call(t, http.MethodPost, "/api/scan-pay/scan", token, &apirequest.ScanPayScanRequest{
			QrCode: client.config.qrCode,
		}, scanned), http.StatusOK)
		result := client.call(t, http.MethodPost, "/api/scan-pay/pay", token, &apirequest.ScanPayAddPayRequest{
			Id:     scanned.Id,
			Amount: scanned.Amount + 1,
			Passwd: client.config.securityPwd,
		}, &apiresponse.ScanPayAddPayResponse{})
		assertAPIError(t, result, http.StatusBadRequest)
	})
}

func TestScanPaySuccessAndTerminalRetry(t *testing.T) {
	client := newAPIClient()
	if !client.config.runScanPay {
		t.Skip("single-use financial fixture; set WALLET_API_RUN_SCANPAY=1 after resetting the demo database")
	}

	token := client.login(t)
	scanned := &apiresponse.ScanPayScanResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/scan-pay/scan", token, &apirequest.ScanPayScanRequest{
		QrCode: client.config.qrCode,
	}, scanned), http.StatusOK)

	paid := &apiresponse.ScanPayAddPayResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/scan-pay/pay", token, &apirequest.ScanPayAddPayRequest{
		Id: scanned.Id, Amount: scanned.Amount, Passwd: client.config.securityPwd,
	}, paid), http.StatusOK)
	if paid.Status != 1 || paid.Amount != scanned.Amount {
		t.Fatalf("unexpected payment response: %#v", paid)
	}

	retry := client.call(t, http.MethodPost, "/api/scan-pay/pay", token, &apirequest.ScanPayAddPayRequest{
		Id: scanned.Id, Amount: scanned.Amount, Passwd: client.config.securityPwd,
	}, &apiresponse.ScanPayAddPayResponse{})
	assertAPIError(t, retry, http.StatusBadRequest)

	transactions := &apiresponse.TransactionListResponse{}
	assertStatus(t, client.call(t, http.MethodGet, "/api/transaction?page_index=1&page_size=25&class=4", token, nil, transactions), http.StatusOK)
	matches := 0
	for _, transaction := range transactions.Data {
		if transaction.Amount == -scanned.Amount || transaction.Amount == scanned.Amount {
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("ScanPay transaction matches=%d, want exactly 1; data=%#v", matches, transactions.Data)
	}

	var transactionID string
	for _, transaction := range transactions.Data {
		if transaction.Amount == -scanned.Amount || transaction.Amount == scanned.Amount {
			transactionID = transaction.Id
			break
		}
	}
	if _, err := strconv.ParseInt(transactionID, 10, 64); err != nil {
		t.Fatalf("invalid transaction ID %q: %v", transactionID, err)
	}
	detail := &apiresponse.TransactionDetailResponse{}
	assertStatus(t, client.call(t, http.MethodGet, "/api/transaction/detail/"+transactionID, token, nil, detail), http.StatusOK)
	if detail.Data == nil || detail.Data.Id != transactionID {
		t.Fatalf("transaction detail does not match list item: %#v", detail.Data)
	}

	otherMember := uniqueRegistration()
	otherRegistration := &apiresponse.RegistrationResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/registration", "", otherMember, otherRegistration), http.StatusOK)
	foreignDetail := client.call(t, http.MethodGet, "/api/transaction/detail/"+transactionID, otherRegistration.Token, nil, &apiresponse.TransactionDetailResponse{})
	assertAPIError(t, foreignDetail, http.StatusBadRequest)
}
