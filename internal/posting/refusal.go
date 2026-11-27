package posting

import (
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func IsRefusal(err error) (*httpx.APIError, bool) {
	var api *httpx.APIError
	if errors.As(err, &api) && api.Status == http.StatusUnprocessableEntity {
		return api, true
	}
	return nil, false
}
