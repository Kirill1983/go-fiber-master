package repositoryTests

import (
	"testing"
)

func TestRepository(t *testing.T) {
	t.Run("TestRepository_Search", TestRepository_Search)
	t.Run("TestRepository_OrderBy", TestRepository_OrderBy)
}
