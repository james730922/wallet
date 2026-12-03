//go:build api_blackbox

package api_test

import (
	"net/http"
	"testing"

	apienums "github.com/james730922/wallet/service/internal/dto/enums"
	apirequest "github.com/james730922/wallet/service/internal/dto/request"
	apiresponse "github.com/james730922/wallet/service/internal/dto/response"
)

func TestSecurityPasswordFunctions(t *testing.T) {
	client := newAPIClient()
	token := client.login(t)

	t.Run("configured member is not first use", func(t *testing.T) {
		response := &apiresponse.SecurityPasswdFirstUseResponse{}
		result := client.call(t, http.MethodGet, "/api/security-passwd/first", token, nil, response)
		assertStatus(t, result, http.StatusOK)
		if response.Status != 0 {
			t.Fatalf("first-use status=%d, want 0 for configured demo member", response.Status)
		}
	})

	t.Run("wrong security password is rejected", func(t *testing.T) {
		result := client.call(t, http.MethodPost, "/api/security-passwd/identifier", token, &apirequest.SecurityPasswdIdentifierRequest{
			Passwd: "000000",
		}, &apiresponse.SecurityPasswdIdentifierResponse{})
		assertAPIError(t, result, http.StatusBadRequest)
	})

	t.Run("correct security password returns token", func(t *testing.T) {
		response := &apiresponse.SecurityPasswdIdentifierResponse{}
		result := client.call(t, http.MethodPost, "/api/security-passwd/identifier", token, &apirequest.SecurityPasswdIdentifierRequest{
			Passwd: client.config.securityPwd,
		}, response)
		assertStatus(t, result, http.StatusOK)
		if response.Token == "" {
			t.Fatal("security password identifier returned an empty token")
		}
	})

	t.Run("security password length boundaries", func(t *testing.T) {
		for _, password := range []string{"12345", "1234567", "abcdef"} {
			result := client.call(t, http.MethodPost, "/api/security-passwd/update", token, &apirequest.SecurityPasswdUpdateRequest{
				Type:      apienums.SecurityPasswdUpdateTypeUpdatePwd,
				Passwd:    client.config.securityPwd,
				NewPasswd: password,
			}, &apiresponse.SecurityPasswdUpdateResponse{})
			assertAPIError(t, result, http.StatusBadRequest)
		}
	})
}

func TestSecurityPasswordStateFlow(t *testing.T) {
	client := newAPIClient()
	requireMutating(t, client)

	member := uniqueRegistration()
	registered := &apiresponse.RegistrationResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/registration", "", member, registered), http.StatusOK)

	first := &apiresponse.SecurityPasswdFirstUseResponse{}
	assertStatus(t, client.call(t, http.MethodGet, "/api/security-passwd/first", registered.Token, nil, first), http.StatusOK)
	if first.Status != 1 {
		t.Fatalf("new member first-use status=%d, want 1", first.Status)
	}

	assertStatus(t, client.call(t, http.MethodPost, "/api/security-passwd/update", registered.Token, &apirequest.SecurityPasswdUpdateRequest{
		Type:      apienums.SecurityPasswdUpdateTypeFirstToAdd,
		NewPasswd: "654321",
	}, &apiresponse.SecurityPasswdUpdateResponse{}), http.StatusOK)

	identified := &apiresponse.SecurityPasswdIdentifierResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/security-passwd/identifier", registered.Token, &apirequest.SecurityPasswdIdentifierRequest{
		Passwd: "654321",
	}, identified), http.StatusOK)
	if identified.Token == "" {
		t.Fatal("configured security password did not produce a verification token")
	}

	forgotten := &apiresponse.SecurityPasswdForgetResponse{}
	assertStatus(t, client.call(t, http.MethodPost, "/api/security-passwd/forget", registered.Token, &apirequest.SecurityPasswdForgetRequest{
		Mobile:      member.Mobile,
		QqAccount:   member.QqAcount,
		Name:        member.Name,
		LoginPasswd: member.Passwd,
	}, forgotten), http.StatusOK)
	if forgotten.Token == "" {
		t.Fatal("forget flow did not return a one-time reset token")
	}

	reset := &apirequest.SecurityPasswdUpdateRequest{
		Type:      apienums.SecurityPasswdUpdateTypeForgetToUpdate,
		NewPasswd: "456789",
		Token:     forgotten.Token,
	}
	assertStatus(t, client.call(t, http.MethodPost, "/api/security-passwd/update", registered.Token, reset, &apiresponse.SecurityPasswdUpdateResponse{}), http.StatusOK)

	reused := client.call(t, http.MethodPost, "/api/security-passwd/update", registered.Token, reset, &apiresponse.SecurityPasswdUpdateResponse{})
	assertAPIError(t, reused, http.StatusUnauthorized)
	assertStatus(t, client.call(t, http.MethodPost, "/api/security-passwd/identifier", registered.Token, &apirequest.SecurityPasswdIdentifierRequest{
		Passwd: "456789",
	}, &apiresponse.SecurityPasswdIdentifierResponse{}), http.StatusOK)
}
