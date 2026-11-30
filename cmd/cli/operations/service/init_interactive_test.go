// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package service

import (
	"encoding/hex"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func testDBConfig() *dbConfig {
	return &dbConfig{
		Host:     "127.0.0.1",
		Port:     "3306",
		Name:     "gitfox",
		User:     "gitfox",
		Password: "db-password",
	}
}

func readSavedEnv(t *testing.T, existing map[string]string) map[string]string {
	t.Helper()

	workspace := t.TempDir()
	envPath, err := saveEnvFile(existing, testDBConfig(), workspace, "gitfox.example.com", "http://zentao.example.com/api.php/v1", "http://gitfox.example.com")
	require.NoError(t, err)

	envMap, err := godotenv.Read(envPath)
	require.NoError(t, err)
	return envMap
}

func assertGeneratedPassword(t *testing.T, password string) {
	t.Helper()

	require.Len(t, password, 64)
	_, err := hex.DecodeString(password)
	require.NoError(t, err)
}

func TestSaveEnvFileGeneratesPipelineAuthPassword(t *testing.T) {
	envMap := readSavedEnv(t, nil)

	password := envMap["GITFOX_PIPELINE_AUTH_PASSWORD"]
	assertGeneratedPassword(t, password)
	require.NotEqual(t, "cd65d97989fcb1fdb0d82471c3238a3c", password)
}

func TestSaveEnvFileGeneratesDifferentPasswordsPerInstall(t *testing.T) {
	first := readSavedEnv(t, nil)["GITFOX_PIPELINE_AUTH_PASSWORD"]
	second := readSavedEnv(t, nil)["GITFOX_PIPELINE_AUTH_PASSWORD"]

	assertGeneratedPassword(t, first)
	assertGeneratedPassword(t, second)
	require.NotEqual(t, first, second)
}

func TestSaveEnvFilePreservesCustomPipelineAuthPassword(t *testing.T) {
	envMap := readSavedEnv(t, map[string]string{
		"GITFOX_PIPELINE_AUTH_PASSWORD": "custom-pipeline-secret",
	})

	require.Equal(t, "custom-pipeline-secret", envMap["GITFOX_PIPELINE_AUTH_PASSWORD"])
}

func TestSaveEnvFileRotatesLegacyPipelineAuthPassword(t *testing.T) {
	envMap := readSavedEnv(t, map[string]string{
		"GITFOX_PIPELINE_AUTH_PASSWORD": "cd65d97989fcb1fdb0d82471c3238a3c",
	})

	password := envMap["GITFOX_PIPELINE_AUTH_PASSWORD"]
	assertGeneratedPassword(t, password)
	require.NotEqual(t, "cd65d97989fcb1fdb0d82471c3238a3c", password)
}
