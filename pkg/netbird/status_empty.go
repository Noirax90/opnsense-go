package netbird

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnmarshalJSON accepts the empty array the plugin returns while NetBird is
// stopped (it cannot decode `netbird status --json` then) as an empty status.
func (s *Status) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*s = Status{}
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return err
		}
		if len(arr) > 0 {
			return fmt.Errorf("netbird status: unexpected non-empty array")
		}
		*s = Status{}
		return nil
	}
	type plain Status
	return json.Unmarshal(data, (*plain)(s))
}
