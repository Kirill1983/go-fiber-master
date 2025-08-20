package accountTests

import (
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"go-fiber-test-job/src/config"
	"go-fiber-test-job/src/database"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	arrayUtil "go-fiber-test-job/src/utils/array"
	numberUtil "go-fiber-test-job/src/utils/number"
	orderUtil "go-fiber-test-job/src/utils/order"
	typeUtil "go-fiber-test-job/src/utils/type"
	"go-fiber-test-job/test"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type Params struct {
	Status  *entities.AccountStatus
	OrderBy *string
	Search  *string
	Count   *int
	Offset  *int
}

var statusOn = entities.AccountStatusOn
var statusOff = entities.AccountStatusOn

func TestGetAccountsRoute_SuccessNoParams(t *testing.T) {
	testGetAccountRoute(t, Params{})
}

func TestGetAccountsRoute_SuccessParamsOffsetAndCount(t *testing.T) {
	params := Params{
		Count:  typeUtil.Int(2),
		Offset: typeUtil.Int(1),
	}
	testGetAccountRoute(t, params)
}

func TestGetAccountsRoute_SuccessParamsStatus(t *testing.T) {
	params := Params{
		Status: &statusOn,
	}
	testGetAccountRoute(t, params)
}

func TestGetAccountsRoute_SuccessParamsOrderBy(t *testing.T) {
	params := Params{
		OrderBy: typeUtil.String("id DESC, memo ASC"),
	}
	testGetAccountRoute(t, params)
}

func TestGetAccountsRoute_SuccessParamsStatusAndOrderBy(t *testing.T) {
	params := Params{
		Status:  &statusOff,
		OrderBy: typeUtil.String("updated_at DESC"),
	}
	testGetAccountRoute(t, params)
}

func TestGetAccountsRoute_SuccessParamsOffsetAndCountAndSearchAndStatusAndOrderBy(t *testing.T) {
	params := Params{
		Count:   typeUtil.Int(2),
		Offset:  typeUtil.Int(0),
		Search:  typeUtil.String("ab"),
		Status:  &statusOn,
		OrderBy: typeUtil.String("updated_at ASC"),
	}
	testGetAccountRoute(t, params)
}

func testGetAccountRoute(t *testing.T, params Params) {
	query := url.Values{}

	dbCount := accountModuleDto.DEFAULT_ACCOUNT_COUNT
	dbOffset := accountModuleDto.DEFAULT_ACCOUNT_OFFSET

	if params.Count != nil {
		query.Add("Count", numberUtil.IntToString(*params.Count))
		dbCount = *params.Count
	}

	if params.Offset != nil {
		query.Add("Offset", numberUtil.IntToString(*params.Offset))
		dbOffset = *params.Offset
	}

	var dbStatus entities.AccountStatus
	if params.Status != nil {
		query.Add("Status", string(*params.Status))
		dbStatus = *params.Status
	}

	dbOrderBy := make(map[string]string)
	if params.OrderBy != nil {
		query.Add("OrderBy", *params.OrderBy)
		dbOrderBy, _ = orderUtil.GetOrderByParamsSecure(*params.OrderBy, ",", accountModuleDto.GetAvailableAccountSortFieldList)
	}

	var dbSearch *string
	if params.Search != nil {
		query.Add("Search", *params.Search)
		dbSearch = params.Search
	}

	u := &url.URL{
		Path:     fmt.Sprintf("/account"),
		RawQuery: query.Encode(),
	}

	accounts, total := database.GetAccountsAndTotal(dbStatus, dbSearch, dbOrderBy, dbOffset, dbCount)

	request := httptest.NewRequest("GET", u.String(), nil)
	request.Header.Set("X-API-Key", config.AppConfig.AdminXApiKey)
	response, _ := test.TestApp.Test(request)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	// Read the response body and parse JSON
	var responseDto accountModuleDto.GetAccountResponseDto
	err := json.NewDecoder(response.Body).Decode(&responseDto)
	assert.Nil(t, err)

	assert.NotNil(t, responseDto.Offset, "Offset parameter should exist")
	assert.NotNil(t, responseDto.Count, "Count parameter should exist")
	assert.NotNil(t, responseDto.Total, "Total parameter should exist")
	assert.NotNil(t, responseDto.List, "List parameter should exist")

	assert.Equal(t, dbOffset, responseDto.Offset)
	assert.Equal(t, dbCount, responseDto.Count)
	assert.Equal(t, total, responseDto.Total)
	assert.Equal(t, len(accounts), len(responseDto.List))

	for _, accountDto := range responseDto.List {
		conditions := []func(account *entities.Account) bool{
			func(a *entities.Account) bool {
				return a.Id == accountDto.Id
			},
		}
		account := arrayUtil.FindItem(accounts, conditions)
		test.CompareAccount(t, *account, accountDto)
	}

	if params.OrderBy != nil {
		assert.Equal(t, true, test.TestListSort(responseDto.List, *params.OrderBy), "List is not sorted")
	}

}
