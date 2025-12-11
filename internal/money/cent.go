// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package money

import (
	"fmt"
	"math"
	"strconv"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xerrors"
)

const (
	// ErrInvalidMoneyValue is returned when a money value cannot be parsed.
	ErrInvalidMoneyValue xerrors.Error = "money value must be a number or string"
)

// Cent represents a monetary amount in USD cents. This avoids floating-point
// precision issues by storing the amount as an integer.
//
// The zero value represents $0.00.
type Cent struct {
	cents int
	isSet bool
}

// UnmarshalJSON implements the json.Unmarshaler interface to handle both string
// and number representations of monetary values. It converts dollar amounts to
// cents.
func (c *Cent) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		c.cents = 0
		c.isSet = false

		return nil
	}

	var numValue float64
	if err := sonic.Unmarshal(data, &numValue); err == nil {
		c.cents = int(math.Round(numValue * 100))
		c.isSet = true

		return nil
	}

	var strValue string
	if err := sonic.Unmarshal(data, &strValue); err != nil {
		return fmt.Errorf("%w, got: %s", ErrInvalidMoneyValue, string(data))
	}

	if strValue == "" {
		c.cents = 0
		c.isSet = false

		return nil
	}

	parsed, err := strconv.ParseFloat(strValue, 64)
	if err != nil {
		return fmt.Errorf("parsing money string %q: %w", strValue, err)
	}

	c.cents = int(math.Round(parsed * 100))
	c.isSet = true

	return nil
}

// MarshalJSON implements the json.Marshaler interface to output as a float in
// dollars.
func (c Cent) MarshalJSON() ([]byte, error) {
	if !c.isSet {
		return []byte("null"), nil
	}

	json, err := sonic.Marshal(c.Dollars())
	if err != nil {
		return nil, fmt.Errorf("marshaling money value: %w", err)
	}

	return json, nil
}

// Cents returns the amount in cents (e.g., $7.99 returns 799). Returns 0 if not
// set.
func (c Cent) Cents() int {
	return c.cents
}

// Dollars returns the amount in dollars as a float64 (e.g., 799 cents returns
// 7.99). Returns 0.0 if not set.
func (c Cent) Dollars() float64 {
	return float64(c.cents) / 100.0
}

// String returns the amount formatted as dollars with 2 decimal places
// (e.g., "$7.99"). Returns "$0.00" if not set.
func (c Cent) String() string {
	return fmt.Sprintf("$%.2f", c.Dollars())
}

// IsSet returns true if a monetary value was explicitly provided.
func (c Cent) IsSet() bool {
	return c.isSet
}
