package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Dinh dang gia tri trong cache, dung de thu nghiem tuong thich du lieu:
//
//	v1     ghi tho, doc tho (giong podinfo goc)
//	expand ghi tho, doc duoc ca gia tri tho lan gia tri v2
//	v2     ghi v2, doc duoc ca gia tri tho lan gia tri v2
//	strict ghi v2, chi doc duoc gia tri v2
type cacheEnvelope struct {
	Format string `json:"format"`
	Data   string `json:"data"`
}

var errLegacyCacheValue = errors.New("value is not in the v2 format")

func encodeCacheValue(format string, value []byte) string {
	if format == "v2" || format == "strict" {
		b, _ := json.Marshal(cacheEnvelope{Format: "v2", Data: base64.StdEncoding.EncodeToString(value)})
		return string(b)
	}
	return string(value)
}

func decodeCacheValue(format string, stored string) ([]byte, error) {
	if format == "" || format == "v1" {
		return []byte(stored), nil
	}
	var env cacheEnvelope
	if err := json.Unmarshal([]byte(stored), &env); err == nil && env.Format == "v2" {
		return base64.StdEncoding.DecodeString(env.Data)
	}
	if format == "strict" {
		return nil, errLegacyCacheValue
	}
	return []byte(stored), nil
}
