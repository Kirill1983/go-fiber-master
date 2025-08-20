package seeds

import (
	"github.com/shopspring/decimal"
	"go-fiber-test-job/src/database/entities"
	timeUtil "go-fiber-test-job/src/utils/time"
	typeUtil "go-fiber-test-job/src/utils/type"
)

var ACCOUNTS struct {
	ACCOUNT_1 entities.Account
	ACCOUNT_2 entities.Account
	ACCOUNT_3 entities.Account
	ACCOUNT_4 entities.Account
}

func FillAccountList() []entities.Account {
	ACCOUNTS.ACCOUNT_1 = entities.Account{
		Id:        1,
		Address:   "3JTCWLKubxuuXXnmQPxx43nP2LJAcPSL1W",
		Balance:   decimal.RequireFromString("0.96224397"),
		Status:    entities.AccountStatusOn,
		Name:      "Abc1 TAG",
		Rank:      1,
		Memo:      typeUtil.String(""),
		CreatedAt: timeUtil.GetUnixTime(),
		UpdatedAt: timeUtil.GetUnixTime(),
	}
	ACCOUNTS.ACCOUNT_2 = entities.Account{
		Id:        2,
		Address:   "38JeTiYSS2Y4kSxHXNH6kmH5kjm8sodDvU",
		Balance:   decimal.RequireFromString("0.00056665"),
		Status:    entities.AccountStatusOn,
		Name:      "Abc2",
		Rank:      2,
		Memo:      typeUtil.String("TAG memo"),
		CreatedAt: timeUtil.GetUnixTime(),
		UpdatedAt: timeUtil.GetUnixTime(),
	}
	ACCOUNTS.ACCOUNT_3 = entities.Account{
		Id:        3,
		Address:   "34bMmbjiiK5WfV2ZtgZGxTAGycJGNPEqjE",
		Balance:   decimal.NewFromInt(0),
		Status:    entities.AccountStatusOff,
		Name:      "Abc2",
		Rank:      3,
		Memo:      typeUtil.String("old memo 3"),
		CreatedAt: timeUtil.GetUnixTime(),
		UpdatedAt: timeUtil.GetUnixTime(),
	}
	ACCOUNTS.ACCOUNT_4 = entities.Account{
		Id:        4,
		Address:   "1CmSPVJifmK3HXqy2tYgbTSb4eExK4wqYT",
		Balance:   decimal.RequireFromString("0.07134313"),
		Status:    entities.AccountStatusOff,
		Name:      "New Ab1c",
		Rank:      100,
		CreatedAt: timeUtil.GetUnixTime(),
		UpdatedAt: timeUtil.GetUnixTime(),
	}
	return []entities.Account{
		ACCOUNTS.ACCOUNT_1,
		ACCOUNTS.ACCOUNT_2,
		ACCOUNTS.ACCOUNT_3,
		ACCOUNTS.ACCOUNT_4,
	}
}

func GetAccountList() []entities.Account {
	return []entities.Account{
		ACCOUNTS.ACCOUNT_1,
		ACCOUNTS.ACCOUNT_2,
		ACCOUNTS.ACCOUNT_3,
		ACCOUNTS.ACCOUNT_4,
	}
}
