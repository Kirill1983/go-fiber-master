package accountModule

import (
	errorHelpers "go-fiber-test-job/src/common/error-helpers"
	"go-fiber-test-job/src/database"
	"go-fiber-test-job/src/database/entities"
	"gorm.io/gorm"
)

func getAccounts(status entities.AccountStatus, search *string, orderParams map[string]string, offset int, count int) ([]*entities.Account, int64) {
	return database.GetAccountsAndTotal(status, search, orderParams, offset, count)
}

func createAccount(address string, status entities.AccountStatus, name string, rank int, memo *string) (*entities.Account, error) {
	var account *entities.Account
	transactionError := database.DbConn.Transaction(func(tx *gorm.DB) error {
		if database.IsAddressExists(tx, address) {
			return errorHelpers.RespondConflictError("Address already exists")
		}
		newAccount, err := database.CreateAccount(tx, entities.CreateAccount(address, status, name, rank, memo))
		if err != nil {
			return err
		}
		account = newAccount
		return nil
	}, database.DefaultTxOptions)
	if transactionError != nil {
		return nil, transactionError
	}
	return account, nil
}
