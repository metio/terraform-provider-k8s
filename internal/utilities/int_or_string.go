/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package utilities

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// IntOrString holds the value of a Kubernetes int-or-string field as Terraform sees it: a string.
type IntOrString string

// MarshalJSON emits a JSON number when the value is a canonical int32, the way intstr.Parse reads it:
// the decimal text of the number without leading zeros or a plus sign. Every other value, such as
// "25%", "http" or "0080", stays a JSON string.
func (v IntOrString) MarshalJSON() ([]byte, error) {
	s := string(v)
	if n, err := strconv.ParseInt(s, 10, 32); err == nil && strconv.FormatInt(n, 10) == s {
		return []byte(s), nil
	}
	return json.Marshal(s)
}

// UnmarshalJSON accepts a JSON string as is and an integer JSON number as its decimal text.
func (v *IntOrString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*v = IntOrString(s)
		return nil
	}
	var n int64
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("int-or-string value must be a string or an integer: %s", data)
	}
	*v = IntOrString(strconv.FormatInt(n, 10))
	return nil
}
