package accountModuleDto

import (
	"go-fiber-test-job/src/database/entities"
)

type AccountDto struct {
	Id        int64   `json:"id" example:"1"`
	Address   string  `json:"address" example:"1JzfdUygUFk2M6KS3ngFMGRsy5vsH4N37a"`
	Balance   string  `json:"balance" example:"12.1234"`
	Status    string  `json:"status" example:"On"`
	Name      string  `json:"name" example:"Btc"`
	Rank      int     `json:"rank" example:"1"`
	Memo      *string `json:"memo" example:"abc"`
	CreatedAt int64   `json:"created_at" example:"1600000000000"`
	UpdatedAt int64   `json:"updated_at" example:"1600000000000"`
}

func CreateAccountDto(account *entities.Account) AccountDto {
	return AccountDto{
		Id:        account.Id,
		Address:   account.Address,
		Balance:   account.Balance.String(),
		Status:    string(account.Status),
		Name:      account.Name,
		Rank:      int(account.Rank),
		Memo:      account.Memo,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
	}
}
