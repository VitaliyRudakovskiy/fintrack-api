package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

func Hash(value any) (string, error) {
	bytes, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("convert json to bytes: %w", err)
	}

	sum := sha256.Sum256([]byte(bytes))
	return hex.EncodeToString(sum[:]), nil
}
