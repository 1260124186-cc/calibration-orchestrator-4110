package codec

import (
	"encoding/json"
	"io"
)

func Decode(body io.Reader, target any) error { return json.NewDecoder(body).Decode(target) }
func Encode(target any) ([]byte, error)       { return json.Marshal(target) }
