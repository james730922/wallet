//go:build api_blackbox

package api_test

import (
	"net/http"
	"testing"

	apienums "github.com/james730922/wallet/service/internal/dto/enums"
	apirequest "github.com/james730922/wallet/service/internal/dto/request"
	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

func TestAuthenticationAndTokenState(t *testing.T) {
	client := newAPIClient()

	t.Run("removed captcha endpoint", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, client.config.baseURL+"/api/captcha/register", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("removed endpoint status=%d, want 404", resp.StatusCode)
		}
	})

	t.Run("protected endpoint rejects missing token", func(t *testing.T) {
		result := client.call(t, http.MethodGet, "/api/banks", "", nil, &apiresponse.BankListResponse{})
		assertAPIError(t, result, http.StatusUnauthorized)
	})

	t.Run("malformed JSON is rejected", func(t *testing.T) {
		result := client.raw(t, http.MethodPost, "/api/login", "", jsonContentType, []byte{0xff, 0xff, 0xff})
		assertAPIError(t, result, http.StatusBadRequest)
	})

	t.Run("login logout revokes token", func(t *testing.T) {
		token := client.login(t)
		banks := &apiresponse.BankListResponse{}
		assertStatus(t, client.call(t, http.MethodGet, "/api/banks", token, nil, banks), http.StatusOK)

		logout := &apiresponse.LogoutResponse{}
		assertStatus(t, client.call(t, http.MethodPost, "/api/logout", token, nil, logout), http.StatusOK)
		if logout.Status != apienums.LogoutStatusSuccess {
			t.Fatalf("logout status=%d, want Success", logout.Status)
		}

		result := client.call(t, http.MethodGet, "/api/banks", token, nil, &apiresponse.BankListResponse{})
		assertAPIError(t, result, http.StatusUnauthorized)
	})
}

func TestRegistrationEquivalenceClasses(t *testing.T) {
	client := newAPIClient()
	valid := uniqueRegistration()

	cases := []struct {
		name string
		edit func(*apirequest.RegistrationRequest)
	}{
		{name: "missing mobile", edit: func(request *apirequest.RegistrationRequest) { request.Mobile = "" }},
		{name: "password below lower boundary", edit: func(request *apirequest.RegistrationRequest) {
			request.Passwd = "abc1234"
			request.ConfirmPasswd = request.Passwd
		}},
		{name: "password confirmation mismatch", edit: func(request *apirequest.RegistrationRequest) { request.ConfirmPasswd = "other123" }},
		{name: "QQ below lower boundary", edit: func(request *apirequest.RegistrationRequest) { request.QqAcount = "1234" }},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			request := cloneRegistration(t, valid)
			testCase.edit(request)
			result := client.call(t, http.MethodPost, "/api/registration", "", request, &apiresponse.RegistrationResponse{})
			assertAPIError(t, result, http.StatusBadRequest)
		})
	}
}

func cloneRegistration(t *testing.T, source *apirequest.RegistrationRequest) *apirequest.RegistrationRequest {
	t.Helper()
	clone := *source
	return &clone
}

func TestUpdatePasswordCannotTargetAnotherMember(t *testing.T) {
	client := newAPIClient()
	requireMutating(t, client)

	secondary := uniqueRegistration()
	secondaryRegistration := &apiresponse.RegistrationResponse{}
	registration := client.call(t, http.MethodPost, "/api/registration", "", secondary, secondaryRegistration)
	assertStatus(t, registration, http.StatusOK)

	primaryToken := client.login(t)
	result := client.call(t, http.MethodPost, "/api/update-pwd", primaryToken, &apirequest.LoginUpdatePasswdRequest{
		CountryCode:      secondary.CountryCode,
		Mobile:           secondary.Mobile,
		Passwd:           secondary.Passwd,
		NewPasswd:        "change123",
		ConfirmNewPasswd: "change123",
	}, &apiresponse.LoginUpdatePasswdResponse{})
	assertAPIError(t, result, http.StatusForbidden)

	login := &apiresponse.LoginResponse{}
	unchanged := client.call(t, http.MethodPost, "/api/login", "", &apirequest.LoginRequest{
		CountryCode: secondary.CountryCode,
		Mobile:      secondary.Mobile,
		Passwd:      secondary.Passwd,
	}, login)
	assertStatus(t, unchanged, http.StatusOK)
}

func TestUpdatePasswordRotatesToken(t *testing.T) {
	client := newAPIClient()
	requireMutating(t, client)

	member := uniqueRegistration()
	registered := &apiresponse.RegistrationResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/registration", "", member, registered), http.StatusOK)

	updated := &apiresponse.LoginUpdatePasswdResponse{}
	result := client.call(t, http.MethodPost, "/api/update-pwd", registered.Token, &apirequest.LoginUpdatePasswdRequest{
		CountryCode:      member.CountryCode,
		Mobile:           member.Mobile,
		Passwd:           member.Passwd,
		NewPasswd:        "updated123",
		ConfirmNewPasswd: "updated123",
	}, updated)
	assertStatus(t, result, http.StatusOK)
	if updated.Token == "" || updated.Token == registered.Token {
		t.Fatalf("password update did not rotate token: old=%q new=%q", registered.Token, updated.Token)
	}

	oldToken := client.call(t, http.MethodGet, "/api/banks", registered.Token, nil, &apiresponse.BankListResponse{})
	assertAPIError(t, oldToken, http.StatusUnauthorized)
	assertStatus(t, client.call(t, http.MethodGet, "/api/banks", updated.Token, nil, &apiresponse.BankListResponse{}), http.StatusOK)

	login := &apiresponse.LoginResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/login", "", &apirequest.LoginRequest{
		CountryCode: member.CountryCode,
		Mobile:      member.Mobile,
		Passwd:      "updated123",
	}, login), http.StatusOK)
}
