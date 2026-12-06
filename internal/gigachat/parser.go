package gigachat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

func parseStrictJSON[T any](raw string, target *T) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("empty model response")
	}
	if strings.HasPrefix(trimmed, "```") {
		return errors.New("model response contains a code fence")
	}
	if !strings.HasPrefix(trimmed, "{") {
		return errors.New("model response must start with a JSON object")
	}

	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("strict JSON parse failed: %w", err)
	}

	var extra struct{}
	if err := decoder.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("extra data after JSON object: %w", err)
	} else if err == nil {
		return errors.New("extra JSON object after response")
	}

	return nil
}
