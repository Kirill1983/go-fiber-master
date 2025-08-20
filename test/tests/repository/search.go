package repositoryTests

import (
	"github.com/stretchr/testify/assert"
	"go-fiber-test-job/src/database"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	arrayUtil "go-fiber-test-job/src/utils/array"
	"go-fiber-test-job/test"
	"go-fiber-test-job/test/seeds"
	"testing"
)

func TestRepository_Search(t *testing.T) {
	t.Run("TestRepository_SkipSearch", TestRepository_SkipSearch)
	t.Run("TestRepository_Search_Name", TestRepository_SearchName)
	t.Run("TestRepository_Search_Address", TestRepository_SearchAddress)
	t.Run("TestRepository_Search_Memo", TestRepository_SearchMemo)
	t.Run("TestRepository_Search_Address_Name_Memo", TestRepository_SearchAddressNameMemo)
}

func TestRepository_SkipSearch(t *testing.T) {
	expectedAccounts := []entities.Account{
		seeds.ACCOUNTS.ACCOUNT_1,
		seeds.ACCOUNTS.ACCOUNT_2,
		seeds.ACCOUNTS.ACCOUNT_3,
		seeds.ACCOUNTS.ACCOUNT_4}
	expectedTotal := int64(4)

	accounts, total := database.GetAccountsAndTotal("", nil, make(map[string]string), accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)
	compare(t, accounts, total, expectedAccounts, expectedTotal)
}

func TestRepository_SearchName(t *testing.T) {
	search := "bc"
	expectedAccounts := []entities.Account{
		seeds.ACCOUNTS.ACCOUNT_1,
		seeds.ACCOUNTS.ACCOUNT_2,
		seeds.ACCOUNTS.ACCOUNT_3}
	expectedTotal := int64(3)

	accounts, total := database.GetAccountsAndTotal("", &search, make(map[string]string), accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)
	compare(t, accounts, total, expectedAccounts, expectedTotal)
}

func TestRepository_SearchAddress(t *testing.T) {
	search := "HX"
	expectedAccounts := []entities.Account{
		seeds.ACCOUNTS.ACCOUNT_2,
		seeds.ACCOUNTS.ACCOUNT_4}
	expectedTotal := int64(2)

	accounts, total := database.GetAccountsAndTotal("", &search, make(map[string]string), accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)
	compare(t, accounts, total, expectedAccounts, expectedTotal)
}

func TestRepository_SearchMemo(t *testing.T) {
	search := "memo"
	expectedAccounts := []entities.Account{
		seeds.ACCOUNTS.ACCOUNT_2,
		seeds.ACCOUNTS.ACCOUNT_3}
	expectedTotal := int64(2)

	accounts, total := database.GetAccountsAndTotal("", &search, make(map[string]string), accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)
	compare(t, accounts, total, expectedAccounts, expectedTotal)
}

func TestRepository_SearchAddressNameMemo(t *testing.T) {
	search := "TAG"
	expectedAccounts := []entities.Account{
		seeds.ACCOUNTS.ACCOUNT_1,
		seeds.ACCOUNTS.ACCOUNT_2,
		seeds.ACCOUNTS.ACCOUNT_3}
	expectedTotal := int64(3)

	accounts, total := database.GetAccountsAndTotal("", &search, make(map[string]string), accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)
	compare(t, accounts, total, expectedAccounts, expectedTotal)
}

func compare(t *testing.T, accounts []*entities.Account, total int64, expectedAccounts []entities.Account, expectedTotal int64) {

	for _, expAccount := range expectedAccounts {
		conditions := []func(account *entities.Account) bool{
			func(a *entities.Account) bool {
				return a.Id == expAccount.Id
			},
		}
		account := arrayUtil.FindItem(accounts, conditions)
		test.CompareAccountsWithoutDates(t, *account, expAccount)
	}
	assert.Equal(t, total, expectedTotal)
}
