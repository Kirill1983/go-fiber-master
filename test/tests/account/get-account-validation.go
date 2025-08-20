package accountTests

import (
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	errorHelpers "go-fiber-test-job/src/common/error-helpers"
	"go-fiber-test-job/src/config"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	numberUtil "go-fiber-test-job/src/utils/number"
	typeUtil "go-fiber-test-job/src/utils/type"
	"go-fiber-test-job/test"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAccount_GetValidation(t *testing.T) {
	validationTests := []struct {
		name         string
		params       accountModuleDto.GetAccountRequestDto
		expectedCode int
		expectedBody errorHelpers.ResponseBadRequestErrorHTTP
	}{
		{
			"FailInvalidOffsetMinValue",
			accountModuleDto.GetAccountRequestDto{Offset: -5},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Offset must be greater than or equal 0"},
		},
		{
			"FailInvalidCountMinValue",
			accountModuleDto.GetAccountRequestDto{Count: -1},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Count must be greater than or equal 1"},
		},
		{
			"FailInvalidCountMaxValue",
			accountModuleDto.GetAccountRequestDto{Count: 101},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Count must be less than or equal 100"},
		},
		{
			"FailInvalidStatus",
			accountModuleDto.GetAccountRequestDto{Status: "invalid status"},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("%s must be one of the next values: %s", "Status", strings.Join(entities.AccountStatusList, ","))},
		},
		{
			"FailInvalidOrderBy",
			accountModuleDto.GetAccountRequestDto{OrderBy: "invalid order by"},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "invalid order by parameter: invalid order by"},
		},
		{
			"FailInvalidOrderByMaxLength",
			accountModuleDto.GetAccountRequestDto{OrderBy: strings.Repeat("OrderBy", 255)},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "OrderBy must be shorter than or equal to 255 characters"},
		},
		{
			"FailInvalidSearchEmptyString",
			accountModuleDto.GetAccountRequestDto{Search: typeUtil.String("")},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Search must be longer than or equal to 1 character or not set at all"},
		},
	}
	for _, validationTest := range validationTests {
		t.Run("TestGetAccountsRoute"+validationTest.name, func(t *testing.T) {
			type Params struct {
				Count   int                    `json:"count"`
				Offset  int                    `json:"offset"`
				Search  *string                `json:"search"`
				Status  entities.AccountStatus `json:"status"`
				OrderBy string                 `json:"orderBy"`
			}
			params := &Params{
				Count:   validationTest.params.Count,
				Offset:  validationTest.params.Offset,
				Search:  validationTest.params.Search,
				Status:  validationTest.params.Status,
				OrderBy: validationTest.params.OrderBy,
			}

			query := url.Values{}
			query.Add("Count", numberUtil.IntToString(params.Count))
			query.Add("Offset", numberUtil.IntToString(params.Offset))
			if params.Search != nil {
				query.Add("Search", *params.Search)
			}
			query.Add("Status", string(params.Status))
			query.Add("OrderBy", params.OrderBy)

			u := &url.URL{
				Path:     fmt.Sprintf("/account"),
				RawQuery: query.Encode(),
			}

			request := httptest.NewRequest("GET", u.String(), nil)
			request.Header.Set("X-API-Key", config.AppConfig.AdminXApiKey)
			response, err := test.TestApp.Test(request)
			assert.Equal(t, validationTest.expectedCode, response.StatusCode)

			// Read the response body and parse JSON
			var responseDto errorHelpers.ResponseBadRequestErrorHTTP
			err = json.NewDecoder(response.Body).Decode(&responseDto)
			assert.Nil(t, err)

			assert.NotNil(t, responseDto.Success, "Success parameter should exist")
			assert.NotNil(t, responseDto.Message, "Message parameter should exist")

			assert.Equal(t, validationTest.expectedBody.Success, responseDto.Success)
			assert.Equal(t, validationTest.expectedBody.Message, responseDto.Message)
		})
	}
}
