package accountTests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	errorHelpers "go-fiber-test-job/src/common/error-helpers"
	"go-fiber-test-job/src/config"
	"go-fiber-test-job/src/database"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	timeUtil "go-fiber-test-job/src/utils/time"
	"go-fiber-test-job/test"
	"go-fiber-test-job/test/seeds"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestCreateAccountRoute_FailAddressAlreadyExists(t *testing.T) {
	accountInfo := seeds.ACCOUNTS.ACCOUNT_1
	type Params struct {
		Address string                 `json:"address"`
		Status  entities.AccountStatus `json:"status"`
		Name    string                 `json:"name"`
		Rank    int                    `json:"rank"`
		Memo    *string                `json:"memo"`
	}
	params := &Params{
		Address: accountInfo.Address,
		Status:  entities.AccountStatusOn,
		Name:    "1",
		Rank:    1,
	}
	body, _ := json.Marshal(params)

	u := &url.URL{
		Path: fmt.Sprintf("/account"),
	}

	assert.Equal(t, true, database.IsAddressExists(nil, params.Address), "Address must exists")

	request := httptest.NewRequest("POST", u.String(), bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-Key", config.AppConfig.AdminXApiKey)
	response, _ := test.TestApp.Test(request)
	assert.Equal(t, http.StatusConflict, response.StatusCode)

	// Read the response body and parse JSON
	var responseDto errorHelpers.ResponseBadRequestErrorHTTP
	err := json.NewDecoder(response.Body).Decode(&responseDto)
	assert.Nil(t, err)

	assert.NotNil(t, responseDto.Success, "Success parameter should exist")
	assert.NotNil(t, responseDto.Message, "Message parameter should exist")

	assert.Equal(t, false, responseDto.Success)
	assert.Equal(t, "Address already exists", responseDto.Message)
}

func TestCreateAccountRoute_Success(t *testing.T) {
	start := timeUtil.GetUnixTime()
	type Params struct {
		Address string                 `json:"address"`
		Status  entities.AccountStatus `json:"status"`
		Name    string                 `json:"name"`
		Rank    int                    `json:"rank"`
		Memo    *string                `json:"memo"`
	}
	params := &Params{
		Address: "32AaKxGbdhGMSGutcZjspFq9U89jJHW1um",
		Status:  entities.AccountStatusOn,
		Name:    "Abc",
		Rank:    1,
	}
	body, _ := json.Marshal(params)

	u := &url.URL{
		Path: fmt.Sprintf("/account"),
	}

	assert.Equal(t, false, database.IsAddressExists(nil, params.Address), "Address must not exists")

	request := httptest.NewRequest("POST", u.String(), bytes.NewBuffer(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-Key", config.AppConfig.AdminXApiKey)
	response, _ := test.TestApp.Test(request)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	// Read the response body and parse JSON
	var responseDto accountModuleDto.AccountDto
	err := json.NewDecoder(response.Body).Decode(&responseDto)
	assert.Nil(t, err)

	assert.NotNil(t, responseDto.Id, "Id parameter should exist")
	assert.NotNil(t, responseDto.Address, "Address parameter should exist")
	assert.NotNil(t, responseDto.Balance, "Balance parameter should exist")
	assert.NotNil(t, responseDto.Status, "Status parameter should exist")
	assert.NotNil(t, responseDto.CreatedAt, "CreatedAt parameter should exist")
	assert.NotNil(t, responseDto.UpdatedAt, "UpdatedAt parameter should exist")

	accountAfter := database.GetAccountByAddress(params.Address)
	assert.NotNil(t, accountAfter)

	assert.Equal(t, responseDto.Id, accountAfter.Id)
	assert.Equal(t, responseDto.Address, accountAfter.Address)
	assert.Equal(t, responseDto.Balance, accountAfter.Balance.String())
	assert.Equal(t, responseDto.Status, string(accountAfter.Status))
	assert.Equal(t, responseDto.CreatedAt, accountAfter.CreatedAt)
	assert.Equal(t, responseDto.UpdatedAt, accountAfter.UpdatedAt)
	assert.GreaterOrEqual(t, responseDto.CreatedAt, start)
	assert.GreaterOrEqual(t, responseDto.UpdatedAt, start)

	test.CompareAccount(t, accountAfter, responseDto)
}
