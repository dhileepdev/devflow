package remediation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxResponseBytes = 64 << 10

func DecodeResponse(
	reader io.Reader,
) (ProviderResponse, error) {
	data, err := io.ReadAll(
		io.LimitReader(reader, MaxResponseBytes+1),
	)

	if err != nil {
		return ProviderResponse{}, err
	}

	if len(data) > MaxResponseBytes {
		return ProviderResponse{}, fmt.Errorf(
			"provider response exceeds size limit",
		)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var response ProviderResponse

	if err := decoder.Decode(&response); err != nil {
		return ProviderResponse{}, err
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return ProviderResponse{}, fmt.Errorf(
			"unexpected trailing response content",
		)
	}

	return response, nil
}

func validText(value string, limit int) bool {
	if strings.TrimSpace(value) == "" ||
		len(value) > limit ||
		!utf8.ValidString(value) {

		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) ||
			unicode.Is(unicode.Cf, r) {

			return false
		}
	}

	return true
}

func ValidateResponse(
	request ProviderRequest,
	response ProviderResponse,
) error {
	if request.SchemaVersion != 1 ||
		response.SchemaVersion != 1 {

		return fmt.Errorf("unsupported schema version")
	}

	if len(request.RuleIDs) == 0 ||
		len(request.RuleIDs) > 100 {

		return fmt.Errorf("invalid requested rule count")
	}

	allowed := make(map[string]bool)

	for _, ruleID := range request.RuleIDs {
		if _, exists := Lookup(ruleID); !exists {
			return fmt.Errorf("unrecognized requested rule")
		}

		if allowed[ruleID] {
			return fmt.Errorf("duplicate requested rule")
		}

		allowed[ruleID] = true
	}

	if len(response.Suggestions) != len(allowed) {
		return fmt.Errorf(
			"incomplete or excessive suggestions",
		)
	}

	seen := make(map[string]bool)

	for _, suggestion := range response.Suggestions {
		if !allowed[suggestion.RuleID] {
			return fmt.Errorf(
				"provider introduced an unknown rule",
			)
		}

		if seen[suggestion.RuleID] {
			return fmt.Errorf(
				"duplicate provider suggestion",
			)
		}

		seen[suggestion.RuleID] = true

		if !validText(suggestion.Explanation, 1500) {
			return fmt.Errorf("invalid explanation")
		}

		if !validText(suggestion.Verification, 500) {
			return fmt.Errorf("invalid verification guidance")
		}

		if len(suggestion.Actions) == 0 ||
			len(suggestion.Actions) > 5 {

			return fmt.Errorf("invalid action count")
		}

		for _, action := range suggestion.Actions {
			if !validText(action, 500) {
				return fmt.Errorf("invalid action")
			}
		}
	}

	return nil
}
