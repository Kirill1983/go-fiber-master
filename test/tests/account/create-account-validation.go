package accountTests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	errorHelpers "go-fiber-test-job/src/common/error-helpers"
	"go-fiber-test-job/src/config"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	typeUtil "go-fiber-test-job/src/utils/type"
	"go-fiber-test-job/test"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAccount_CreateValidation(t *testing.T) {
	validationTests := []struct {
		name         string
		params       accountModuleDto.PostCreateAccountRequestDto
		expectedCode int
		expectedBody errorHelpers.ResponseBadRequestErrorHTTP
	}{
		{
			"FailNoBody",
			accountModuleDto.PostCreateAccountRequestDto{},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Address format is wrong"},
		},
		{
			"FailInvalidAddress",
			accountModuleDto.PostCreateAccountRequestDto{Address: "invalid address"},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: "Address format is wrong"},
		},
		{
			"FailInvalidStatus",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "invalid status"},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("%s must be one of the next values: %s", "Status", strings.Join(entities.AccountStatusList, ","))},
		},
		{
			"FailInvalidRankBelow",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "On", Name: "a", Rank: -1},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("Rank must be greater than or equal 0")},
		},
		{
			"FailInvalidRankUpper",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "On", Name: "a", Rank: 101},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("Rank must be less than or equal 100")},
		},
		{
			"FailInvalidNameEmpty",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "On", Rank: 100, Name: ""},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("Name must be longer than or equal to 1 character")},
		},
		{
			"FailInvalidName256Chars",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "On", Rank: 100, Name: "THIS STRING IS 256 CHARACTERS xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("Name must be shorter than or equal to 255 characters")},
		},
		{
			"FailInvalidMemoEmptyString",
			accountModuleDto.PostCreateAccountRequestDto{Address: "14yqg2y3a6HMgW9MiF5tVPAH4Dr1uxGKFJ", Status: "On", Rank: 100, Name: "1", Memo: typeUtil.String("")},
			http.StatusBadRequest,
			errorHelpers.ResponseBadRequestErrorHTTP{Success: false, Message: fmt.Sprintf("Memo must be longer than or equal to 1 character or not set at all")},
		},
	}
	for _, validationTest := range validationTests {
		t.Run("TestCreateAccountRoute"+validationTest.name, func(t *testing.T) {
			type Params struct {
				Address string                 `json:"address"`
				Status  entities.AccountStatus `json:"status"`
				Name    string                 `json:"name"`
				Rank    int                    `json:"rank"`
				Memo    *string                `json:"memo"`
			}
			params := &Params{
				Address: validationTest.params.Address,
				Status:  validationTest.params.Status,
				Name:    validationTest.params.Name,
				Rank:    validationTest.params.Rank,
				Memo:    validationTest.params.Memo,
			}
			body, _ := json.Marshal(params)

			u := &url.URL{
				Path: fmt.Sprintf("/account"),
			}

			request := httptest.NewRequest("POST", u.String(), bytes.NewBuffer(body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-API-Key", config.AppConfig.AdminXApiKey)
			response, _ := test.TestApp.Test(request)
			assert.Equal(t, validationTest.expectedCode, response.StatusCode)

			// Read the response body and parse JSON
			var responseDto errorHelpers.ResponseBadRequestErrorHTTP
			err := json.NewDecoder(response.Body).Decode(&responseDto)
			assert.Nil(t, err)

			assert.NotNil(t, responseDto.Success, "Success parameter should exist")
			assert.NotNil(t, responseDto.Message, "Message parameter should exist")

			assert.Equal(t, validationTest.expectedBody.Success, responseDto.Success)
			assert.Equal(t, validationTest.expectedBody.Message, responseDto.Message)
		})
	}
}
