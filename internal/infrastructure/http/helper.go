package http

import "encoding/json"

func UnmarshalJSON(data []byte, out any) error {
	return json.Unmarshal(data, out)
}