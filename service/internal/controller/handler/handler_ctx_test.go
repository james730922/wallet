package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/dto/response"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

var handlerTestLoggerOnce sync.Once

func initHandlerTestLogger() {
	handlerTestLoggerOnce.Do(logger.TestMock)
}

func TestBindJSONUsesJSON(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	want := &request.LoginRequest{
		CountryCode: "886",
		Mobile:      "0912345678",
		Passwd:      "secret",
	}
	body, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	ginCtx.Request = httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(body))
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	got := &request.LoginRequest{}
	if err := (CtxHandler{}).BindJSON(ginCtx, got); err != nil {
		t.Fatalf("BindJSON() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BindJSON() = %v, want %v", got, want)
	}
}

func TestBindJSONAcceptsJSON(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	body := `{"country_code":"86","mobile":"13800000000","passwd":"demo1234"}`
	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	ginCtx.Request = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	ginCtx.Request.Header.Set("Content-Type", "application/json")
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	got := &request.LoginRequest{}
	if err := (CtxHandler{}).BindJSON(ginCtx, got); err != nil {
		t.Fatalf("BindJSON() error = %v", err)
	}
	if got.CountryCode != "86" || got.Mobile != "13800000000" || got.Passwd != "demo1234" {
		t.Fatalf("BindJSON() = %v", got)
	}
}

func TestResponseJSONUsesJSON(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	want := &response.LoginResponse{
		Token:       "test-token",
		CountryCode: "86",
		Mobile:      "13800000000",
	}
	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	if err := (CtxHandler{}).ResponseJSONStatusOK(ginCtx, want); err != nil {
		t.Fatalf("ResponseJSONStatusOK() error = %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != ContentTypeJSON {
		t.Fatalf("Content-Type = %q, want %q", got, ContentTypeJSON)
	}

	got := &response.LoginResponse{}
	if err := json.Unmarshal(recorder.Body.Bytes(), got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("response = %v, want %v", got, want)
	}
}

func TestResponseJSONReturnsJSONWhenRequested(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	ginCtx.Request = httptest.NewRequest(http.MethodGet, "/api/example", nil)
	ginCtx.Request.Header.Set("Accept", "application/json")
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	payload := &response.LoginResponse{Token: "test-token"}
	if err := (CtxHandler{}).ResponseJSONStatusOK(ginCtx, payload); err != nil {
		t.Fatalf("ResponseJSONStatusOK() error = %v", err)
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q", got)
	}
	if !strings.Contains(recorder.Body.String(), `"token":"test-token"`) {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestResponseJSONErrorUsesJSON(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	if err := (CtxHandler{}).ResponseJSONError(ginCtx, errs.MobileEmpty); err != nil {
		t.Fatalf("ResponseJSONError() error = %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	got := &response.ErrorResponse{}
	if err := json.Unmarshal(recorder.Body.Bytes(), got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Code == "" || got.Message == "" {
		t.Fatalf("error response is empty: %v", got)
	}
}

func TestResponseJSONErrorPreservesDefinedHTTPStatus(t *testing.T) {
	initHandlerTestLogger()
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	self := ctxs.SetSessionID(context.Background(), "test-session")
	ctxs.SetSelfContext(self, ginCtx)

	if err := (CtxHandler{}).ResponseJSONError(ginCtx, errs.AuthOperationForbidden); err != nil {
		t.Fatalf("ResponseJSONError() error = %v", err)
	}
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestSanitizeLogPayloadRedactsPasswords(t *testing.T) {
	payload := map[string]interface{}{
		"passwd":         "login-secret",
		"new_passwd":     "new-secret",
		"login_password": "reset-secret",
		"token":          "token-is-outside-this-change",
		"nested": map[string]interface{}{
			"securityPasswd": "payment-secret",
		},
	}

	got := sanitizeLogPayload(payload)
	for _, secret := range []string{"login-secret", "new-secret", "reset-secret", "payment-secret"} {
		if strings.Contains(got, secret) {
			t.Fatalf("sanitizeLogPayload() leaked %q in %s", secret, got)
		}
	}
	if strings.Count(got, "[REDACTED]") != 4 {
		t.Fatalf("sanitizeLogPayload() = %s, want four redacted fields", got)
	}
	if !strings.Contains(got, "token-is-outside-this-change") {
		t.Fatalf("sanitizeLogPayload() unexpectedly changed token: %s", got)
	}
}
