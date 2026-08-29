package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/wojciechmagda/olap-benchmark-suite/internal/schema"
)

type DriveRecord struct {
	ID            int64
	Date          time.Time
	SerialNumber  string
	Model         string
	CapacityBytes int64
	Failure       int
	Smart         map[string]*int64
}

type FailureRateByModel struct {
	Model            string  `json:"model"`
	AvgFailureRate   float64 `json:"avg_failure_rate"`
	SampleCount      int64   `json:"sample_count"`
}

func (r DriveRecord) MarshalJSON() ([]byte, error) {
	out := map[string]any{
		"id":             r.ID,
		"date":           r.Date.Format("2006-01-02"),
		"serial_number":  r.SerialNumber,
		"model":          r.Model,
		"capacity_bytes": r.CapacityBytes,
		"failure":        r.Failure,
	}
	for _, col := range schema.SmartColumns {
		if v, ok := r.Smart[col]; ok && v != nil {
			out[col] = *v
		}
	}
	return json.Marshal(out)
}

func (r *DriveRecord) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if err := decodeRequiredString(raw, "date", func(v string) error {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return err
		}
		r.Date = t
		return nil
	}); err != nil {
		return err
	}
	if err := decodeRequiredString(raw, "serial_number", func(v string) error {
		r.SerialNumber = v
		return nil
	}); err != nil {
		return err
	}
	if err := decodeRequiredString(raw, "model", func(v string) error {
		r.Model = v
		return nil
	}); err != nil {
		return err
	}
	if err := decodeRequiredInt64(raw, "capacity_bytes", func(v int64) error {
		r.CapacityBytes = v
		return nil
	}); err != nil {
		return err
	}
	if err := decodeRequiredInt(raw, "failure", func(v int) error {
		r.Failure = v
		return nil
	}); err != nil {
		return err
	}

	r.Smart = make(map[string]*int64)
	for _, col := range schema.SmartColumns {
		msg, ok := raw[col]
		if !ok {
			continue
		}
		val, err := parseOptionalInt64(msg)
		if err != nil {
			return fmt.Errorf("%s: %w", col, err)
		}
		if val != nil {
			r.Smart[col] = val
		}
	}
	return nil
}

func decodeRequiredString(raw map[string]json.RawMessage, key string, set func(string) error) error {
	msg, ok := raw[key]
	if !ok {
		return fmt.Errorf("%s is required", key)
	}
	var v string
	if err := json.Unmarshal(msg, &v); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return set(v)
}

func decodeRequiredInt64(raw map[string]json.RawMessage, key string, set func(int64) error) error {
	msg, ok := raw[key]
	if !ok {
		return fmt.Errorf("%s is required", key)
	}
	var v int64
	if err := json.Unmarshal(msg, &v); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return set(v)
}

func decodeRequiredInt(raw map[string]json.RawMessage, key string, set func(int) error) error {
	msg, ok := raw[key]
	if !ok {
		return fmt.Errorf("%s is required", key)
	}
	var v int
	if err := json.Unmarshal(msg, &v); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return set(v)
}

func parseOptionalInt64(msg json.RawMessage) (*int64, error) {
	var s string
	if err := json.Unmarshal(msg, &s); err == nil {
		if s == "" {
			return nil, nil
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		return &v, nil
	}
	var v int64
	if err := json.Unmarshal(msg, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func ValuesFromCSV(fields []string) (DriveRecord, error) {
	if len(fields) < len(schema.DataColumns) {
		return DriveRecord{}, fmt.Errorf("expected at least %d columns, got %d", len(schema.DataColumns), len(fields))
	}

	date, err := time.Parse("2006-01-02", fields[0])
	if err != nil {
		return DriveRecord{}, fmt.Errorf("date: %w", err)
	}
	capacity, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return DriveRecord{}, fmt.Errorf("capacity_bytes: %w", err)
	}
	failure, err := strconv.Atoi(fields[4])
	if err != nil {
		return DriveRecord{}, fmt.Errorf("failure: %w", err)
	}

	rec := DriveRecord{
		Date:          date,
		SerialNumber:  fields[1],
		Model:         fields[2],
		CapacityBytes: capacity,
		Failure:       failure,
		Smart:         make(map[string]*int64),
	}

	for i, col := range schema.SmartColumns {
		idx := i + 5
		if idx >= len(fields) {
			break
		}
		val, err := parseCSVInt64(fields[idx])
		if err != nil {
			return DriveRecord{}, fmt.Errorf("%s: %w", col, err)
		}
		if val != nil {
			rec.Smart[col] = val
		}
	}
	return rec, nil
}

func parseCSVInt64(s string) (*int64, error) {
	if s == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r DriveRecord) InsertArgs() []any {
	args := make([]any, len(schema.DataColumns))
	args[0] = r.Date
	args[1] = r.SerialNumber
	args[2] = r.Model
	args[3] = r.CapacityBytes
	args[4] = r.Failure
	for i, col := range schema.SmartColumns {
		args[i+5] = nullableInt64(r.Smart[col])
	}
	return args
}

func nullableInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
