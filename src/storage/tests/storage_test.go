package tests

import (
	"testing"

	"github.com/davidkuridza/yarr/src/storage"
)

func dbtest(t *testing.T, testcase func(t *testing.T, db storage.Storage)) {
	t.Run("sqlite", func(t *testing.T) {
		t.Parallel()
		db, err := storage.New(":memory:")
		if err != nil {
			t.Fatalf("failed to init storage: %v", err)
		}
		testcase(t, db)
	})
}
