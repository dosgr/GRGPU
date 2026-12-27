// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// One credit equals 100000000 credit quanta. The smallest unit is 0.00000001 credit.
// This is not a conventional microcredit, which would be 0.000001.
const quantaPerCredit int64 = 100000000

func formatCredits(q int64) string {
	sign := ""
	if q < 0 {
		sign = "-"
		q = -q
	}
	return fmt.Sprintf("%s%d.%08d", sign, q/quantaPerCredit, q%quantaPerCredit)
}

func parseCredits(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty credit amount")
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("invalid credit amount")
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, fmt.Errorf("invalid credit amount")
	}
	var frac int64
	if len(parts) == 2 {
		if len(parts[1]) > 8 {
			return 0, fmt.Errorf("credit amount has more than 8 decimal places")
		}
		pad := parts[1] + strings.Repeat("0", 8-len(parts[1]))
		frac, err = strconv.ParseInt(pad, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid credit amount")
		}
	}
	q := whole*quantaPerCredit + frac
	if neg {
		q = -q
	}
	return q, nil
}
