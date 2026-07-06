package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cz-ip-service/src/vo"
)

func newTestSearchService(t *testing.T) *SearchService {
	t.Helper()
	return &SearchService{
		Config: &vo.Config{
			DbPath: filepath.ToSlash(t.TempDir()),
			V4File: "cz88_public_v4.czdb",
			V6File: "cz88_public_v6.czdb",
		},
	}
}

func createTestDBFile(t *testing.T, ss *SearchService, dateDir, fileName string) {
	t.Helper()
	dir := filepath.Join(ss.Config.DbPath, dateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("create db dir failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("test"), 0644); err != nil {
		t.Fatalf("create db file failed: %v", err)
	}
}

func TestIsDBDirCompleteRequiresBothV4AndV6(t *testing.T) {
	ss := newTestSearchService(t)

	createTestDBFile(t, ss, "20260101", ss.Config.V4File)
	complete, err := ss.isDBDirComplete("20260101")
	if err != nil {
		t.Fatalf("isDBDirComplete failed: %v", err)
	}
	if complete {
		t.Fatal("directory with only v4 db should not be complete")
	}

	createTestDBFile(t, ss, "20260101", ss.Config.V6File)
	complete, err = ss.isDBDirComplete("20260101")
	if err != nil {
		t.Fatalf("isDBDirComplete failed: %v", err)
	}
	if !complete {
		t.Fatal("directory with both v4 and v6 db files should be complete")
	}
}

func TestFindLatestLocalDBDirSkipsIncompleteDirs(t *testing.T) {
	ss := newTestSearchService(t)
	createTestDBFile(t, ss, "20260101", ss.Config.V4File)
	createTestDBFile(t, ss, "20260101", ss.Config.V6File)
	createTestDBFile(t, ss, "20260103", ss.Config.V4File)
	createTestDBFile(t, ss, "20260102", ss.Config.V4File)
	createTestDBFile(t, ss, "20260102", ss.Config.V6File)

	latest, err := ss.findLatestLocalDBDir()
	if err != nil {
		t.Fatalf("findLatestLocalDBDir failed: %v", err)
	}
	if latest != "20260102" {
		t.Fatalf("latest complete dir = %q, want %q", latest, "20260102")
	}
}

func TestFindLatestLocalDBDirSkipsTempDirs(t *testing.T) {
	ss := newTestSearchService(t)
	createTestDBFile(t, ss, ".20260103.tmp", ss.Config.V4File)
	createTestDBFile(t, ss, ".20260103.tmp", ss.Config.V6File)
	createTestDBFile(t, ss, "20260102", ss.Config.V4File)
	createTestDBFile(t, ss, "20260102", ss.Config.V6File)

	latest, err := ss.findLatestLocalDBDir()
	if err != nil {
		t.Fatalf("findLatestLocalDBDir failed: %v", err)
	}
	if latest != "20260102" {
		t.Fatalf("latest complete dir = %q, want %q", latest, "20260102")
	}
}

func TestDeleteHistoryFileDeletesOnlyOldDirs(t *testing.T) {
	ss := newTestSearchService(t)
	if err := os.MkdirAll(filepath.Join(ss.Config.DbPath, "keep"), 0755); err != nil {
		t.Fatalf("create keep dir failed: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(ss.Config.DbPath, "old"), 0755); err != nil {
		t.Fatalf("create old dir failed: %v", err)
	}
	rootFile := filepath.Join(ss.Config.DbPath, "czdb.zip")
	if err := os.WriteFile(rootFile, []byte("zip"), 0644); err != nil {
		t.Fatalf("create root file failed: %v", err)
	}

	if err := ss._DeleteHistoryFile("keep"); err != nil {
		t.Fatalf("_DeleteHistoryFile failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ss.Config.DbPath, "keep")); err != nil {
		t.Fatalf("keep dir should remain: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ss.Config.DbPath, "old")); !os.IsNotExist(err) {
		t.Fatalf("old dir should be deleted, stat err: %v", err)
	}
	if _, err := os.Stat(rootFile); err != nil {
		t.Fatalf("root file should remain: %v", err)
	}
}

func TestDBDirNameForVersionSanitizesUnsafeChars(t *testing.T) {
	got := dbDirNameForVersion(" 2026/07/06 12:00 ")
	if got != "2026_07_06_12_00" {
		t.Fatalf("dbDirNameForVersion returned %q", got)
	}
}

func TestBuildCZLatestVersionURLRequiresFileKey(t *testing.T) {
	if _, err := buildCZLatestVersionURL(""); err == nil {
		t.Fatal("buildCZLatestVersionURL should reject empty fileKey")
	}
}

func TestBuildCZLatestVersionURLEncodesFileKey(t *testing.T) {
	got, err := buildCZLatestVersionURL("abc+123")
	if err != nil {
		t.Fatalf("buildCZLatestVersionURL failed: %v", err)
	}
	if !strings.Contains(got, "key=abc%2B123") {
		t.Fatalf("latest version url = %q, want encoded key", got)
	}
}
