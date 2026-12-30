package configstore_test

import (
	"os"
	"testing"

	"github.com/HBulgat/migration-server/store/configstore"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestMySQLStore_Contract(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN not set; skipping MySQL integration test")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect mysql: %v", err)
	}

	store, err := configstore.NewMySQLStore(db)
	if err != nil {
		t.Fatalf("NewMySQLStore failed: %v", err)
	}

	clean := func(t *testing.T) configstore.Store {
		t.Helper()
		for _, tbl := range []string{"migration_task", "gray_rule", "diff_rule", "alert_rule", "alert_template", "sdk_token"} {
			if err := db.Exec("DELETE FROM " + tbl).Error; err != nil {
				t.Fatalf("failed to clean table %s: %v", tbl, err)
			}
		}
		return store
	}

	runTaskContractTests(t, clean)
	runRulesAndAlertContractTests(t, clean)
	runSDKTokenContractTests(t, clean)
}
