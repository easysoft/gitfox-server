// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package pipelineauth

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	// PasswordEnvKey is the environment variable used for pipeline internal authentication.
	PasswordEnvKey = "GITFOX_PIPELINE_AUTH_PASSWORD"

	// legacyPasswordSHA256 是已公开旧默认密码的 SHA-256。
	// 这里保存摘要而不是明文，避免修复后的产物再次携带可直接使用的旧凭据。
	legacyPasswordSHA256 = "24825f1a70b6b4833a7782b2d98912cd9edd9ae5d3c604f4e1e24c889a600cdb"
)

// Generate returns a new random pipeline authentication password.
func Generate() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// IsLegacy reports whether value is the previously published default password.
func IsLegacy(value string) bool {
	sum := sha256.Sum256([]byte(value))
	legacy, err := hex.DecodeString(legacyPasswordSHA256)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(sum[:], legacy) == 1
}

// Apply ensures content contains a non-legacy pipeline authentication password.
// It preserves custom values and only rewrites the target assignment when needed.
func Apply(content []byte) ([]byte, bool, error) {
	envMap, err := godotenv.UnmarshalBytes(content)
	if err != nil {
		return nil, false, fmt.Errorf("parse env: %w", err)
	}

	password := envMap[PasswordEnvKey]
	if password != "" && !IsLegacy(password) {
		return content, false, nil
	}

	newPassword, err := Generate()
	if err != nil {
		return nil, false, fmt.Errorf("generate pipeline auth password: %w", err)
	}
	updated, _ := upsertEnvAssignment(content, PasswordEnvKey, newPassword)
	return updated, true, nil
}

// EnsureFile ensures the env file at path contains a usable pipeline authentication password.
// It respects an explicitly configured process environment variable and never creates a missing file.
func EnsureFile(path string) (bool, error) {
	if value := os.Getenv(PasswordEnvKey); value != "" {
		if IsLegacy(value) {
			return false, fmt.Errorf("%s is set to the compromised legacy default; configure a new random value", PasswordEnvKey)
		}
		return false, nil
	}

	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("stat %s: %w", filepath.Base(path), err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("%s is a symbolic link, refusing to replace it", filepath.Base(path))
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular file", filepath.Base(path))
	}

	original, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}

	updated, changed, err := Apply(original)
	if err != nil {
		return false, err
	}
	if !changed {
		return false, nil
	}
	if err := replaceFileAtomically(path, updated, info.Mode().Perm()); err != nil {
		return false, fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return true, nil
}

// upsertEnvAssignment replaces the active assignment for key, merging duplicates.
// When the key is absent it appends an assignment while preserving the file's line endings.
func upsertEnvAssignment(content []byte, key, value string) ([]byte, bool) {
	lines := bytes.SplitAfter(content, []byte("\n"))
	assignment := []byte(key + "=" + value)
	updated := make([][]byte, 0, len(lines)+1)
	replaced := false
	for _, line := range lines {
		if _, ok := envAssignmentIndent(line, key); ok {
			if !replaced {
				lineEnding := detectLineEnding(line)
				updated = append(updated, append(append([]byte{}, assignment...), lineEnding...))
				replaced = true
			}
			continue
		}
		updated = append(updated, line)
	}

	if !replaced {
		if len(content) > 0 && !bytes.HasSuffix(content, []byte("\n")) {
			updated = append(updated, []byte("\n"))
		}
		newLine := append(append([]byte{}, assignment...), '\n')
		if n := len(updated); n > 0 && len(updated[n-1]) == 0 {
			updated[n-1] = newLine
		} else {
			updated = append(updated, newLine)
		}
	}
	return bytes.Join(updated, nil), true
}

func envAssignmentIndent(line []byte, key string) (int, bool) {
	bodyEnd := len(line)
	if bodyEnd > 0 && line[bodyEnd-1] == '\n' {
		bodyEnd--
	}
	if bodyEnd > 0 && line[bodyEnd-1] == '\r' {
		bodyEnd--
	}

	body := line[:bodyEnd]
	indent := 0
	for indent < len(body) && isEnvWhitespace(body[indent]) {
		indent++
	}
	if indent == len(body) || body[indent] == '#' {
		return 0, false
	}

	rest := body[indent:]
	if bytes.HasPrefix(rest, []byte("export")) && len(rest) > len("export") && isEnvWhitespace(rest[len("export")]) {
		rest = bytes.TrimLeft(rest[len("export"):], " \t")
	}
	if !bytes.HasPrefix(rest, []byte(key)) {
		return 0, false
	}

	rest = rest[len(key):]
	rest = bytes.TrimLeft(rest, " \t")
	if len(rest) == 0 || (rest[0] != '=' && rest[0] != ':') {
		return 0, false
	}
	return indent, true
}

func isEnvWhitespace(c byte) bool {
	return c == ' ' || c == '\t'
}

func detectLineEnding(line []byte) []byte {
	switch {
	case bytes.HasSuffix(line, []byte("\r\n")):
		return []byte("\r\n")
	case bytes.HasSuffix(line, []byte("\n")):
		return []byte("\n")
	default:
		return nil
	}
}

func replaceFileAtomically(path string, content []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	removeTmp := true
	defer func() {
		if removeTmp {
			_ = os.Remove(tmpName)
		}
	}()

	if err := writeFileContentsAndSync(tmp, content, mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	removeTmp = false
	return nil
}

func writeFileContentsAndSync(file *os.File, content []byte, mode os.FileMode) error {
	if err := file.Chmod(mode); err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		return err
	}
	return file.Sync()
}
