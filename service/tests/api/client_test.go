//go:build api_blackbox

package api_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"encoding/json"

	apirequest "github.com/james730922/wallet/service/internal/dto/request"
	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

const jsonContentType = "application/json"

type testConfig struct {
	baseURL       string
	countryCode   string
	mobile        string
	password      string
	securityPwd   string
	qrCode        string
	runMutating   bool
	runScanPay    bool
	requestTimout time.Duration
}

type apiClient struct {
	config testConfig
	http   *http.Client
	device string
}

type apiResponse struct {
	status      int
	contentType string
	traceID     string
	body        []byte
	apiError    *apiresponse.ErrorResponse
}

func loadConfig() testConfig {
	return testConfig{
		baseURL:       envOrDefault("WALLET_API_BASE_URL", "http://127.0.0.1:17801"),
		countryCode:   envOrDefault("WALLET_API_COUNTRY_CODE", "86"),
		mobile:        envOrDefault("WALLET_API_MOBILE", "13800000000"),
		password:      envOrDefault("WALLET_API_PASSWORD", "demo1234"),
		securityPwd:   envOrDefault("WALLET_API_SECURITY_PASSWORD", "123456"),
		qrCode:        envOrDefault("WALLET_API_QR_CODE", "v1.fecLF2eHjRwK19DTCePRfOlmcrBoXN29ZU5wzuP2f3P6IgIn6hNEUDTnC9SRkRRHs49nvfYZlJOzq-h_bUbhCudJwpRYm3z_5mj-sO9qYZjY0be5UiBO_0i3HFicd-tvhXvy5KfKtgA0mPMRgjsk6xzxOuTnw4TfOAu4P5utop9u_zLKiLVwQx0zN7PFSFqbxvVTRQXd8be1xOXO2KI"),
		runMutating:   envBool("WALLET_API_RUN_MUTATING"),
		runScanPay:    envBool("WALLET_API_RUN_SCANPAY"),
		requestTimout: 10 * time.Second,
	}
}

func newAPIClient() *apiClient {
	config := loadConfig()
	return &apiClient{
		config: config,
		device: fmt.Sprintf("wallet-api-blackbox-%d", time.Now().UnixNano()),
		http: &http.Client{
			Timeout: config.requestTimout,
		},
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func (c *apiClient) call(t *testing.T, method, path, token string, request, response interface{}) apiResponse {
	t.Helper()
	result, err := c.execute(method, path, token, request)
	if err != nil {
		t.Fatalf("call %s %s against %s: %v", method, path, c.config.baseURL, err)
	}
	if result.status < http.StatusBadRequest && response != nil {
		if err := json.Unmarshal(result.body, response); err != nil {
			t.Fatalf("decode %s %s into %T (body=%x): %v", method, path, response, result.body, err)
		}
	}
	return result
}

// execute is the non-testing-goroutine variant used by concurrency cases.
// It returns transport and JSON errors instead of calling testing.T.Fatal.
func (c *apiClient) execute(method, path, token string, request interface{}) (apiResponse, error) {
	var result apiResponse

	var body io.Reader
	if request != nil {
		encoded, err := json.Marshal(request)
		if err != nil {
			return result, fmt.Errorf("marshal %T: %w", request, err)
		}
		body = bytes.NewReader(encoded)
	}

	httpRequest, err := http.NewRequest(method, strings.TrimRight(c.config.baseURL, "/")+path, body)
	if err != nil {
		return result, fmt.Errorf("create request: %w", err)
	}
	if request != nil {
		httpRequest.Header.Set("Content-Type", jsonContentType)
	}
	if token != "" {
		httpRequest.Header.Set("Authorization", token)
	}
	httpRequest.Header.Set("X-Device-ID", c.device)

	httpResponse, err := c.http.Do(httpRequest)
	if err != nil {
		return result, err
	}
	defer httpResponse.Body.Close()

	encoded, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return result, fmt.Errorf("read response: %w", err)
	}

	result = apiResponse{
		status:      httpResponse.StatusCode,
		contentType: httpResponse.Header.Get("Content-Type"),
		traceID:     httpResponse.Header.Get("X-Trace-ID"),
		body:        encoded,
	}
	if httpResponse.StatusCode >= http.StatusBadRequest {
		result.apiError = &apiresponse.ErrorResponse{}
		if err := json.Unmarshal(encoded, result.apiError); err != nil {
			return result, fmt.Errorf("decode API error (status=%d body=%x): %w", result.status, encoded, err)
		}
	}
	return result, nil
}

func (c *apiClient) raw(t *testing.T, method, path, token, contentType string, body []byte) apiResponse {
	t.Helper()
	httpRequest, err := http.NewRequest(method, strings.TrimRight(c.config.baseURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create raw request: %v", err)
	}
	if contentType != "" {
		httpRequest.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		httpRequest.Header.Set("Authorization", token)
	}
	httpRequest.Header.Set("X-Device-ID", c.device)

	httpResponse, err := c.http.Do(httpRequest)
	if err != nil {
		t.Fatalf("call raw %s %s: %v", method, path, err)
	}
	defer httpResponse.Body.Close()
	encoded, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		t.Fatalf("read raw response: %v", err)
	}

	result := apiResponse{
		status:      httpResponse.StatusCode,
		contentType: httpResponse.Header.Get("Content-Type"),
		traceID:     httpResponse.Header.Get("X-Trace-ID"),
		body:        encoded,
	}
	if result.status >= http.StatusBadRequest && strings.HasPrefix(result.contentType, jsonContentType) {
		result.apiError = &apiresponse.ErrorResponse{}
		if err := json.Unmarshal(encoded, result.apiError); err != nil {
			t.Fatalf("decode raw API error: %v", err)
		}
	}
	return result
}

func (c *apiClient) login(t *testing.T) string {
	t.Helper()
	response := &apiresponse.LoginResponse{}
	result := c.call(t, http.MethodPost, "/api/login", "", &apirequest.LoginRequest{
		CountryCode: c.config.countryCode,
		Mobile:      c.config.mobile,
		Passwd:      c.config.password,
	}, response)
	assertStatus(t, result, http.StatusOK)
	if response.Token == "" {
		t.Fatal("login succeeded without a token")
	}
	return response.Token
}

func assertStatus(t *testing.T, response apiResponse, want int) {
	t.Helper()
	if response.status != want {
		if response.apiError != nil {
			t.Fatalf("status=%d, want=%d, API error=%s %s", response.status, want, response.apiError.Code, response.apiError.Message)
		}
		t.Fatalf("status=%d, want=%d, body=%q", response.status, want, response.body)
	}
	if response.traceID == "" {
		t.Error("response does not contain X-Trace-ID")
	}
}

func assertAPIError(t *testing.T, response apiResponse, wantStatus int) {
	t.Helper()
	assertStatus(t, response, wantStatus)
	if response.apiError == nil || response.apiError.Code == "" || response.apiError.Message == "" {
		t.Fatalf("status=%d does not contain a structured JSON error: %#v", response.status, response.apiError)
	}
}

func requireMutating(t *testing.T, client *apiClient) {
	t.Helper()
	if !client.config.runMutating {
		t.Skip("state-changing example; set WALLET_API_RUN_MUTATING=1 on a disposable demo database")
	}
}

func uniqueRegistration() *apirequest.RegistrationRequest {
	now := time.Now().UnixNano()
	suffix := fmt.Sprintf("%08d", now%100000000)
	return &apirequest.RegistrationRequest{
		CountryCode:   "86",
		Mobile:        "139" + suffix,
		Passwd:        "test1234",
		ConfirmPasswd: "test1234",
		QqAcount:      fmt.Sprintf("8%d", now%1000000000000000000),
		Name:          "測試會員",
	}
}
