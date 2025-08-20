package accountTests

import (
	"testing"
)

func TestAccountRoute(t *testing.T) {
	// GetAccounts
	t.Run("TestAccount_GetValidation", TestAccount_GetValidation)
	t.Run("TestGetAccountsRoute_SuccessNoParams", TestGetAccountsRoute_SuccessNoParams)
	t.Run("TestGetAccountsRoute_SuccessParamsOffsetAndCount", TestGetAccountsRoute_SuccessParamsOffsetAndCount)
	t.Run("TestGetAccountsRoute_SuccessParamsStatus", TestGetAccountsRoute_SuccessParamsStatus)
	t.Run("TestGetAccountsRoute_SuccessParamsOrderBy", TestGetAccountsRoute_SuccessParamsOrderBy)
	t.Run("TestGetAccountsRoute_SuccessParamsStatusAndOrderBy", TestGetAccountsRoute_SuccessParamsStatusAndOrderBy)
	t.Run("TestGetAccountsRoute_SuccessParamsOffsetAndCountAndSearchAndStatusAndOrderBy", TestGetAccountsRoute_SuccessParamsOffsetAndCountAndSearchAndStatusAndOrderBy)
	// CreateAccount
	t.Run("TestAccount_CreateValidation", TestAccount_CreateValidation)
	t.Run("TestCreateAccountRoute_FailAddressAlreadyExists", TestCreateAccountRoute_FailAddressAlreadyExists)
	t.Run("TestCreateAccountRoute_Success", TestCreateAccountRoute_Success)
}
