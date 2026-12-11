package omnidesk

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ID is a numeric OmniDesk identifier. It accepts JSON numbers and numeric
// strings on unmarshal (live payloads mix both) and always marshals as a
// JSON number. OmniDesk's only non-numeric id (filter_id) is not used here.
type ID int64

// UnmarshalJSON accepts a JSON number or a numeric string.
func (id *ID) UnmarshalJSON(data []byte) error {
	var numeric int64
	if err := json.Unmarshal(data, &numeric); err == nil {
		*id = ID(numeric)

		return nil
	}

	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("%w: id %s", ErrEnvelope, data)
	}

	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: id %s", ErrEnvelope, data)
	}
	*id = ID(parsed)

	return nil
}

// MarshalJSON emits the id as a JSON number.
func (id ID) MarshalJSON() ([]byte, error) {
	out, err := json.Marshal(int64(id))
	if err != nil {
		return nil, fmt.Errorf("marshal id: %w", err)
	}

	return out, nil
}
