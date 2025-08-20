package repositoryTests

import (
	"github.com/stretchr/testify/assert"
	"go-fiber-test-job/src/database"
	"go-fiber-test-job/src/database/entities"
	accountModuleDto "go-fiber-test-job/src/modules/account/dto"
	orderUtil "go-fiber-test-job/src/utils/order"
	"go-fiber-test-job/test"
	"go-fiber-test-job/test/seeds"
	"testing"
)

func TestRepository_OrderBy(t *testing.T) {

	orderByCasesOneField := []string{
		"id ASC",
		"name DESC",
		"address ASC",
		"memo ASC",
	}

	for _, orderByCase := range orderByCasesOneField {
		t.Run("TestRepository_Order_By_"+orderByCase, func(t *testing.T) {
			testOrderBy(t, orderByCase)
		})
	}

	t.Run("TestRepository_Order_By_2_Fields_Name_ID", func(t *testing.T) {
		accounts := testOrderBy(t, "name ASC, id DESC")
		//check second order by id desc
		assert.Equal(t, accounts[1].Id, int64(3))
		assert.Equal(t, accounts[2].Id, int64(2))
	})
}

func testOrderBy(t *testing.T, orderBy string) []*entities.Account {
	orderParams, _ := orderUtil.GetOrderByParamsSecure(orderBy, ",", accountModuleDto.GetAvailableAccountSortFieldList)
	accounts, total := database.GetAccountsAndTotal("", nil, orderParams, accountModuleDto.DEFAULT_ACCOUNT_OFFSET, accountModuleDto.DEFAULT_ACCOUNT_COUNT)

	compare(t, accounts, total, seeds.GetAccountList(), int64(len(seeds.GetAccountList())))
	assert.Equal(t, true, test.TestListSort(accounts, orderBy), "List is not sorted")
	return accounts
}
