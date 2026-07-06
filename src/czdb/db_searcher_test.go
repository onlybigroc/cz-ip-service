package czdb

import (
	"os"
	"testing"

	"cz-ip-service/src/constant"
)

const (
	envV4Path    = "CZDB_TEST_V4_PATH"
	envV6Path    = "CZDB_TEST_V6_PATH"
	envSecretKey = "CZDB_TEST_SECRET_KEY"
	testIPV4     = "112.91.94.38"
	testIPV6     = "240e:456:230:6dac:f862:6bff:fe95:5108"
)

func TestMemoryIPV4(t *testing.T) {
	dbPath, key := requireCZDBTestConfig(t, envV4Path)
	performQuery(testIPV4, dbPath, key, constant.MEMORY, t)
}

func TestMemoryIPV6(t *testing.T) {
	dbPath, key := requireCZDBTestConfig(t, envV6Path)
	performQuery(testIPV6, dbPath, key, constant.MEMORY, t)
}

func requireCZDBTestConfig(t *testing.T, pathEnv string) (string, string) {
	t.Helper()
	dbPath := os.Getenv(pathEnv)
	key := os.Getenv(envSecretKey)
	if dbPath == "" || key == "" {
		t.Skipf("set %s and %s to run real czdb search test", pathEnv, envSecretKey)
	}
	return dbPath, key
}

func performQuery(ip, dbPath, key string, queryType constant.QueryType, t *testing.T) {
	t.Helper()
	searcher, err := NewDbSearcher(dbPath, queryType, key)
	if err != nil {
		t.Fatalf("NewDbSearcher failed: %v", err)
	}
	defer searcher.Close()

	result, err := searcher.Search(ip)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	t.Logf("Query result: %v", result)
}
