// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package pipelineauth

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

const legacyPassword = "cd65d97989fcb1fdb0d82471c3238a3c"

func TestGenerate(t *testing.T) {
	first, err := Generate()
	require.NoError(t, err)
	require.Len(t, first, 64)
	_, err = hex.DecodeString(first)
	require.NoError(t, err)

	second, err := Generate()
	require.NoError(t, err)
	require.NotEqual(t, first, second)
}

func TestApply(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantChanged bool
		check       func(t *testing.T, envMap map[string]string)
	}{
		{
			name:        "missing key is appended",
			content:     "A=1\n",
			wantChanged: true,
			check: func(t *testing.T, envMap map[string]string) {
				require.Len(t, envMap[PasswordEnvKey], 64)
				require.Equal(t, "1", envMap["A"])
			},
		},
		{
			name:        "custom value is preserved",
			content:     "GITFOX_PIPELINE_AUTH_PASSWORD=custom-secret\n",
			wantChanged: false,
			check: func(t *testing.T, envMap map[string]string) {
				require.Equal(t, "custom-secret", envMap[PasswordEnvKey])
			},
		},
		{
			name:        "legacy value is rotated",
			content:     "GITFOX_PIPELINE_AUTH_PASSWORD=" + legacyPassword + "\n",
			wantChanged: true,
			check: func(t *testing.T, envMap map[string]string) {
				require.Len(t, envMap[PasswordEnvKey], 64)
				require.NotEqual(t, legacyPassword, envMap[PasswordEnvKey])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated, changed, err := Apply([]byte(tt.content))
			require.NoError(t, err)
			require.Equal(t, tt.wantChanged, changed)

			envMap, err := godotenv.Unmarshal(string(updated))
			require.NoError(t, err)
			tt.check(t, envMap)
		})
	}
}

func TestApplyMergesDuplicateKeysAndPreservesCRLF(t *testing.T) {
	content := "A=1\r\n" +
		"GITFOX_PIPELINE_AUTH_PASSWORD=" + legacyPassword + "\r\n" +
		"GITFOX_PIPELINE_AUTH_PASSWORD=" + legacyPassword + "\r\n" +
		"B=2\r\n"

	updated, changed, err := Apply([]byte(content))
	require.NoError(t, err)
	require.True(t, changed)

	require.Contains(t, string(updated), "A=1\r\n")
	require.Contains(t, string(updated), "B=2\r\n")
	require.Contains(t, string(updated), "\r\n")
	require.NotContains(t, string(updated), "PASSWORD="+legacyPassword)

	envMap, err := godotenv.Unmarshal(string(updated))
	require.NoError(t, err)
	require.Len(t, envMap[PasswordEnvKey], 64)
}

func TestEnsureFileHonorsEnv(t *testing.T) {
	t.Setenv(PasswordEnvKey, "env-secret")

	envPath := filepath.Join(t.TempDir(), "prod.env")
	require.NoError(t, os.WriteFile(envPath, []byte("A=1\n"), 0600))

	changed, err := EnsureFile(envPath)
	require.NoError(t, err)
	require.False(t, changed)

	content, err := os.ReadFile(envPath)
	require.NoError(t, err)
	require.Equal(t, "A=1\n", string(content))
}

func TestEnsureFileHonorsLegacyEnvValue(t *testing.T) {
	t.Setenv(PasswordEnvKey, legacyPassword)

	envPath := filepath.Join(t.TempDir(), "prod.env")
	require.NoError(t, os.WriteFile(envPath, []byte("A=1\n"), 0600))

	changed, err := EnsureFile(envPath)
	require.NoError(t, err)
	require.False(t, changed)

	content, err := os.ReadFile(envPath)
	require.NoError(t, err)
	require.Equal(t, "A=1\n", string(content))
}

func TestEnsureFileMissingFile(t *testing.T) {
	changed, err := EnsureFile(filepath.Join(t.TempDir(), "prod.env"))
	require.NoError(t, err)
	require.False(t, changed)
}

func TestEnsureFileGeneratesOnceAndPreservesMode(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "prod.env")
	require.NoError(t, os.WriteFile(envPath, []byte("A=1\n"), 0600))

	changed, err := EnsureFile(envPath)
	require.NoError(t, err)
	require.True(t, changed)

	info, err := os.Stat(envPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())

	envMap, err := godotenv.Read(envPath)
	require.NoError(t, err)
	password := envMap[PasswordEnvKey]
	require.Len(t, password, 64)

	changed, err = EnsureFile(envPath)
	require.NoError(t, err)
	require.False(t, changed)

	envMap, err = godotenv.Read(envPath)
	require.NoError(t, err)
	require.Equal(t, password, envMap[PasswordEnvKey])
}

func TestEnsureFileRotatesLegacyValue(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "prod.env")
	require.NoError(t, os.WriteFile(envPath, []byte("GITFOX_PIPELINE_AUTH_PASSWORD="+legacyPassword+"\n"), 0600))

	changed, err := EnsureFile(envPath)
	require.NoError(t, err)
	require.True(t, changed)

	envMap, err := godotenv.Read(envPath)
	require.NoError(t, err)
	require.Len(t, envMap[PasswordEnvKey], 64)
	require.NotEqual(t, legacyPassword, envMap[PasswordEnvKey])
}

func TestEnsureFileRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.env")
	require.NoError(t, os.WriteFile(target, []byte("A=1\n"), 0600))
	link := filepath.Join(dir, "prod.env")
	require.NoError(t, os.Symlink(target, link))

	_, err := EnsureFile(link)
	require.Error(t, err)
	require.Contains(t, err.Error(), "symbolic link")
}
