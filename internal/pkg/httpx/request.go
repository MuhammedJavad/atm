package httpx

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type contextKey string

const UserID contextKey = "X-REQUEST-USERID"

const RequestID = "X-REQUEST-ID"

func User(r *http.Request) string {
	ctx := r.Context()
	id, _ := ctx.Value(UserID).(string)
	return id
}

func ReadJsonBody[T interface{}](r *http.Request, req *T) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}

	// Normalize date-only API fields for standard time.Time decoding.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return err
	}
	for _, name := range []string{"in", "on", "weekStart"} {
		raw, ok := fields[name]
		if !ok {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
		if len(value) != len(time.DateOnly) {
			continue
		}
		date, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return err
		}
		fields[name], err = json.Marshal(date)
		if err != nil {
			return err
		}
	}
	body, err = json.Marshal(fields)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, req); err != nil {
		return err
	}

	return nil
}
