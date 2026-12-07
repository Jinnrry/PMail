package framework

import (
	"encoding/json"
	"errors"
)

// deliveryErrors carries the result for each destination across the plugin boundary.
type deliveryErrors map[string]error

func (results deliveryErrors) MarshalJSON() ([]byte, error) {
	if results == nil {
		return []byte("null"), nil
	}
	messages := make(map[string]*string, len(results))
	for destination, err := range results {
		if err == nil {
			messages[destination] = nil
			continue
		}
		message := err.Error()
		messages[destination] = &message
	}
	return json.Marshal(messages)
}

func (results *deliveryErrors) UnmarshalJSON(data []byte) error {
	var messages map[string]json.RawMessage
	if err := json.Unmarshal(data, &messages); err != nil {
		return err
	}
	if messages == nil {
		*results = nil
		return nil
	}
	decoded := make(deliveryErrors, len(messages))
	for destination, raw := range messages {
		var message *string
		if raw[0] == '{' {
			// Older hosts serialized the concrete error object, sometimes just {}.
			decoded[destination] = errors.New(string(raw))
		} else if err := json.Unmarshal(raw, &message); err != nil {
			return err
		} else if message != nil {
			decoded[destination] = errors.New(*message)
		} else {
			decoded[destination] = nil
		}
	}
	*results = decoded
	return nil
}
