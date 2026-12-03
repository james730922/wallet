package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/pkg/errors"

	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/tools"
)

const ContentTypeJSON = "application/json; charset=utf-8"

func newCtxHandler() CtxHandler { return CtxHandler{} }

type CtxHandler struct{}

// BindRequest 解析並驗證請求；失敗時記錄錯誤並回傳原有錯誤回應，呼叫端必須立即 return。
func BindRequest(ctx *gin.Context, req interface{}) bool {
	if err := Ctx.BindJSON(ctx, req); err != nil {
		logger.ApLog().Error(err)
		Ctx.ResponseJSONError(ctx, err)
		return false
	}
	return true
}

// WriteResult 回傳 Service 的結果；沿用既有 HTTP 狀態、錯誤轉換與輸出失敗處理。
func WriteResult(ctx *gin.Context, payload interface{}, err error) {
	if err != nil {
		Ctx.ResponseJSONError(ctx, err)
		return
	}
	if err := Ctx.ResponseJSONStatusOK(ctx, payload); err != nil {
		logger.ApLog().Error(err)
		Ctx.ResponseJSONError(ctx, err)
	}
}

func (eh CtxHandler) ResponseJSONStatusOK(ctx interface{}, payload interface{}) error {
	return eh.responseJSON(ctx, http.StatusOK, payload)
}

// ResponseJSONError preserves the HTTP status and code of the domain error.
func (eh CtxHandler) ResponseJSONError(ctx interface{}, errMsg error) error {
	parsed := ErrorHandler.Parse(errMsg)
	return eh.responseJSON(ctx, parsed.StatusCode, parsed.InnerError)
}

func (eh CtxHandler) responseJSON(ctx interface{}, status int, payload interface{}) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.Errorf("%s\n %s", e, debug.Stack())
		}
	}()

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return errors.Errorf("%s, type: %T", errs.FrameworkContextErrorType, ctx)
	}
	ginCtx.Data(status, ContentTypeJSON, data)
	eh.loggerResponse(ctx, payload)
	return nil
}

// BindJSON reads GET query parameters or a single JSON object in the request body.
func (eh CtxHandler) BindJSON(ctx interface{}, obj interface{}) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.Errorf("%s\n %s", e, debug.Stack())
		}
	}()
	defer eh.loggerRequest(ctx, obj)

	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return errors.Errorf("%s, type: %T", errs.FrameworkContextErrorType, ctx)
	}
	if ginCtx.Request.Method == http.MethodGet {
		return eh.bindGinMethodGet(ginCtx, obj)
	}
	if contentType := ginCtx.ContentType(); contentType != "" && contentType != "application/json" {
		return errs.FrameworkRequestBodyParseError
	}
	decoder := json.NewDecoder(ginCtx.Request.Body)
	var data json.RawMessage
	if err := decoder.Decode(&data); err != nil {
		return errs.FrameworkRequestBodyParseError
	}
	if len(data) == 0 || data[0] != '{' {
		return errs.FrameworkRequestBodyParseError
	}
	if err := json.Unmarshal(data, obj); err != nil {
		return errs.FrameworkRequestBodyParseError
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return errs.FrameworkRequestBodyParseError
	}
	if err := binding.Validator.ValidateStruct(obj); err != nil {
		return errs.FrameworkRequestBodyParseError
	}
	return nil
}

func (eh CtxHandler) bindGinMethodGet(ctx *gin.Context, obj interface{}) error {
	if err := binding.Query.Bind(ctx.Request, obj); err != nil {
		return errs.FrameworkRequestBodyParseError
	}

	// List endpoints accept flat page_index/page_size query parameters.
	var paging request.PagingRequest
	valPaging := reflect.ValueOf(&paging)
	val := reflect.Indirect(reflect.ValueOf(obj))
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if field.Type() != valPaging.Type() || !field.CanSet() {
			continue
		}
		if err := binding.Query.Bind(ctx.Request, &paging); err != nil {
			return errs.FrameworkRequestBodyParseError
		}
		field.Set(valPaging)
		break
	}
	return nil
}

func (eh CtxHandler) GetParamInt32(ctx interface{}, key string) (int32, error) {
	val, err := eh.getParam(ctx, key)
	if err != nil {
		return 0, nil
	}

	v, err := strconv.ParseInt(val, 10, 32)
	if err != nil {
		return 0, errs.CommonRequestParamParseFailed
	}

	return int32(v), nil
}

func (eh CtxHandler) GetParamInt64(ctx interface{}, key string) (int64, error) {
	val, err := eh.getParam(ctx, key)
	if err != nil {
		return 0, nil
	}

	v, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, errs.CommonRequestParamParseFailed
	}

	return v, nil
}

func (eh CtxHandler) getParam(ctx interface{}, key string) (str string, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.Errorf("%s\n %s", e, debug.Stack())
			return
		}
	}()

	tmpResult := ""

	switch t := ctx.(type) {
	case *gin.Context:
		tv := t.Param(key)
		if tv == "" {
			return "", errs.CommonRequestParamInvalid
		}

		tmpResult = tv
	default:
		m := fmt.Sprintf("%s, type: %v", errs.FrameworkContextErrorType, t)
		panic(m)
	}

	return tmpResult, nil
}

func (eh CtxHandler) loggerRequest(ctx interface{}, payload interface{}) {
	c := ctxs.GetSelfContext(ctx)
	sessionID, ok := ctxs.GetSessionID(c)
	if !ok {
		logger.AccessLog().Errorf("sessionID not found: %v, %v", tools.JsonMarshalString(ctx), sanitizeLogPayload(payload))
		return
	}
	logger.AccessLog().Infof("Req: [sessionID: %s], payload: %s", sessionID, sanitizeLogPayload(payload))
}

func (eh CtxHandler) loggerResponse(ctx interface{}, payload interface{}) {
	c := ctxs.GetSelfContext(ctx)
	sessionID, ok := ctxs.GetSessionID(c)

	logPayload := ""
	switch payload.(type) {
	case []byte:
		logPayload = sanitizeLogPayload(json.RawMessage(payload.([]byte)))
	default:
		logPayload = sanitizeLogPayload(payload)
	}

	if !ok {
		logger.AccessLog().Errorf("sessionID not found: %v, %v \n%s", tools.JsonMarshalString(ctx), logPayload, string(debug.Stack()))
		return
	}
	logger.AccessLog().Infof("Resp: [sessionID: %s], payload: %s", sessionID, logPayload)
}

func sanitizeLogPayload(payload interface{}) string {
	raw, err := json.Marshal(payload)
	if err != nil {
		return `"[UNSERIALIZABLE]"`
	}

	var value interface{}
	if err := json.Unmarshal(raw, &value); err != nil {
		return `"[UNSERIALIZABLE]"`
	}

	redactPasswordFields(value)
	redacted, err := json.Marshal(value)
	if err != nil {
		return `"[UNSERIALIZABLE]"`
	}
	return string(redacted)
}

func redactPasswordFields(value interface{}) {
	switch item := value.(type) {
	case map[string]interface{}:
		for key, field := range item {
			normalizedKey := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
			if strings.Contains(normalizedKey, "passwd") || strings.Contains(normalizedKey, "password") {
				item[key] = "[REDACTED]"
				continue
			}
			redactPasswordFields(field)
		}
	case []interface{}:
		for _, field := range item {
			redactPasswordFields(field)
		}
	}
}
