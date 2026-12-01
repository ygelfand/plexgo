package components

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type StringFloat64 float64

func (s *StringFloat64) UnmarshalJSON(data []byte) error {
	var number float64
	if err := json.Unmarshal(data, &number); err == nil {
		*s = StringFloat64(number)
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("cannot unmarshal %s into StringFloat64", string(data))
	}
	if text == "" {
		*s = 0
		return nil
	}
	val, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return fmt.Errorf("cannot parse string %s as float64 for StringFloat64: %w", text, err)
	}
	*s = StringFloat64(val)
	return nil
}

func (s StringFloat64) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(s))
}

func (s StringFloat64) ToPointer() *StringFloat64 {
	return &s
}
