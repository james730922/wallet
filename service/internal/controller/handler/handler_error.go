package handler

import (
	"encoding/json"
	"net/http"

	"github.com/james730922/wallet/service/internal/dto/response"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newErrorHandler() ErrorHandlerUseCase {
	return ErrorHandlerUseCase{}
}

type ErrorHandlerUseCase struct {
}

type Error struct {
	StatusCode int
	InnerError *response.ErrorResponse
}

func (eh ErrorHandlerUseCase) Marshal(err error) []byte {
	result, marshalErr := json.Marshal(eh.Parse(err).InnerError)
	if marshalErr != nil {
		return []byte{}
	}

	return result
}

func (eh ErrorHandlerUseCase) Parse(err error) *Error {
	e, ok := errs.Parse(err)
	if !ok {
		tmp := errs.CommonUnknownError
		return &Error{
			StatusCode: http.StatusInternalServerError,
			InnerError: &response.ErrorResponse{
				Code:    string(tmp.GetCode()),
				Message: tmp.GetMessage(),
			},
		}
	}

	return &Error{
		StatusCode: e.GetStatusCode(),
		InnerError: &response.ErrorResponse{
			Code:    string(e.GetCode()),
			Message: e.GetMessage(),
		},
	}
}

func (eh ErrorHandlerUseCase) IsDBError(err error) bool {
	selfDefilneError, ok := errs.Parse(err)
	if !ok {
		selfDefilneError = errs.CommonUnknownError
	}

	return selfDefilneError.GetClass() == errs.CodeDB
}
