package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// ComputeSHA256 returns the hexadecimal SHA-256 hash of the given file.
func ComputeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// CheckChecksum checks if the checksum recorded in checksumPath matches the
// current SHA-256 of filePath, and ensures outputPath actually exists.
func CheckChecksum(filePath, checksumPath, outputPath string) bool {
	// First check if the compiled output file exists
	if _, err := os.Stat(outputPath); err != nil {
		return false
	}

	data, err := os.ReadFile(checksumPath)
	if err != nil {
		return false
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return false
	}

	currentHash, err := ComputeSHA256(filePath)
	if err != nil {
		return false
	}

	// Format is typically "<hash>  <filename>" or "<hash> *<filename>"
	fields := strings.Fields(lines[0])
	if len(fields) >= 2 {
		recordedHash := fields[0]
		recordedFile := strings.TrimPrefix(fields[1], "*")
		if strings.EqualFold(recordedHash, currentHash) && (recordedFile == filePath || strings.HasSuffix(filePath, recordedFile)) {
			return true
		}
	}

	return false
}

// WriteChecksum writes the current hash of filePath to checksumPath in standard sha256sum format.
func WriteChecksum(filePath, checksumPath string) error {
	hash, err := ComputeSHA256(filePath)
	if err != nil {
		return err
	}

	content := fmt.Sprintf("%s  %s\n", hash, filePath)
	return os.WriteFile(checksumPath, []byte(content), 0644)
}
