package garmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// BloodPressureMeasurement is a single BP reading.
type BloodPressureMeasurement struct {
	Version                   int     `json:"version"`
	Systolic                  int     `json:"systolic"`
	Diastolic                 int     `json:"diastolic"`
	Pulse                     *int    `json:"pulse"`
	MultiMeasurement          bool    `json:"multiMeasurement"`
	SourceType                string  `json:"sourceType"`
	Notes                     *string `json:"notes"`
	MeasurementTimestampLocal string  `json:"measurementTimestampLocal"`
	MeasurementTimestampGMT   string  `json:"measurementTimestampGMT"`
	Category                  *string `json:"category"`
	CategoryName              *string `json:"categoryName"`
	raw                       json.RawMessage
}

func (b *BloodPressureMeasurement) RawJSON() json.RawMessage { return b.raw }

func (b *BloodPressureMeasurement) SetRaw(data json.RawMessage) { b.raw = data }

// BloodPressureSummary groups measurements for a period.
type BloodPressureSummary struct {
	StartDate         string                     `json:"startDate"`
	EndDate           string                     `json:"endDate"`
	HighSystolic      *int                       `json:"highSystolic"`
	HighDiastolic     *int                       `json:"highDiastolic"`
	LowSystolic       *int                       `json:"lowSystolic"`
	LowDiastolic      *int                       `json:"lowDiastolic"`
	NumOfMeasurements int                        `json:"numOfMeasurements"`
	Category          *string                    `json:"category"`
	CategoryName      *string                    `json:"categoryName"`
	Measurements      []BloodPressureMeasurement `json:"measurements"`
}

// BloodPressureCategoryStats summarizes category days in a range.
type BloodPressureCategoryStats struct {
	From             string `json:"from"`
	Until            string `json:"until"`
	NoOfDaysNormal   int    `json:"noOfDaysNormal"`
	NoOfDaysElevated int    `json:"noOfDaysElevated"`
	NoOfDaysStage1   int    `json:"noOfDaysStage1"`
	NoOfDaysStage2   int    `json:"noOfDaysStage2"`
	NoOfDaysCritical int    `json:"noOfDaysCritical"`
}

// BloodPressureRange is the range, day-view, or weekly response for blood pressure.
type BloodPressureRange struct {
	From                 string                      `json:"from"`
	Until                string                      `json:"until"`
	MeasurementSummaries []BloodPressureSummary      `json:"measurementSummaries"`
	CategoryStats        *BloodPressureCategoryStats `json:"categoryStats"`
	raw                  json.RawMessage
}

func (b *BloodPressureRange) RawJSON() json.RawMessage { return b.raw }

func (b *BloodPressureRange) SetRaw(data json.RawMessage) { b.raw = data }

// BloodPressureDailyLast is the last cuff/manual reading of each day in a range.
type BloodPressureDailyLast struct {
	Entries []BloodPressureMeasurement
	raw     json.RawMessage
}

func (b *BloodPressureDailyLast) RawJSON() json.RawMessage { return b.raw }

func (b *BloodPressureDailyLast) SetRaw(data json.RawMessage) { b.raw = data }

func (b *BloodPressureDailyLast) UnmarshalJSON(data []byte) error {
	var arr []BloodPressureMeasurement
	if err := json.Unmarshal(data, &arr); err == nil {
		b.Entries = arr
		return nil
	}
	var wrap struct {
		Measurements []BloodPressureMeasurement `json:"measurements"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return err
	}
	b.Entries = wrap.Measurements
	return nil
}

// BloodPressureCategories is the category-limit table Garmin uses to classify readings.
// Nested objects stay raw because Connect varies the per-country shape.
type BloodPressureCategories struct {
	DefaultMeasurementCategories json.RawMessage `json:"defaultMeasurementCategories"`
	CountryMeasurementCategories json.RawMessage `json:"countryMeasurementCategories"`
	raw                          json.RawMessage
}

func (b *BloodPressureCategories) RawJSON() json.RawMessage { return b.raw }

func (b *BloodPressureCategories) SetRaw(data json.RawMessage) { b.raw = data }

// BloodPressureLogRequest is the body for logging a manual BP reading.
type BloodPressureLogRequest struct {
	MeasurementTimestampLocal string `json:"measurementTimestampLocal"`
	MeasurementTimestampGMT   string `json:"measurementTimestampGMT"`
	Systolic                  int    `json:"systolic"`
	Diastolic                 int    `json:"diastolic"`
	Pulse                     int    `json:"pulse"`
	SourceType                string `json:"sourceType"`
	Notes                     string `json:"notes,omitempty"`
}

// GetRange retrieves blood pressure measurements between start and end (inclusive).
func (s *BloodPressureService) GetRange(ctx context.Context, start, end time.Time) (*BloodPressureRange, error) {
	path := fmt.Sprintf(
		"/bloodpressure-service/bloodpressure/range/%s/%s?includeAll=true",
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)
	return fetch[BloodPressureRange](ctx, s.client, path)
}

// GetDailyLast retrieves the last blood pressure reading of each day in the range.
func (s *BloodPressureService) GetDailyLast(ctx context.Context, start, end time.Time) (*BloodPressureDailyLast, error) {
	path := fmt.Sprintf(
		"/bloodpressure-service/bloodpressure/daily/last/%s/%s",
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)
	return fetch[BloodPressureDailyLast](ctx, s.client, path)
}

// GetWeekly retrieves weekly blood pressure aggregates between start and end (inclusive).
// Connect weeklyRange expects exactly 364 days inclusive.
func (s *BloodPressureService) GetWeekly(ctx context.Context, start, end time.Time) (*BloodPressureRange, error) {
	path := fmt.Sprintf(
		"/bloodpressure-service/bloodpressure/weeklyRange/%s/%s",
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)
	return fetch[BloodPressureRange](ctx, s.client, path)
}

// GetCategories retrieves the systolic/diastolic limits Garmin uses to classify readings.
func (s *BloodPressureService) GetCategories(ctx context.Context) (*BloodPressureCategories, error) {
	return fetch[BloodPressureCategories](ctx, s.client, "/bloodpressure-service/bloodpressure/category/level")
}

// Log records a manual blood pressure measurement.
func (s *BloodPressureService) Log(ctx context.Context, req *BloodPressureLogRequest) (*BloodPressureMeasurement, error) {
	if req == nil {
		return nil, errors.New("blood pressure request is required")
	}
	if req.SourceType == "" {
		req.SourceType = "MANUAL"
	}
	return send[BloodPressureMeasurement](ctx, s.client, http.MethodPost, "/bloodpressure-service/bloodpressure", req)
}

// Delete removes a blood pressure measurement by calendar date and version.
func (s *BloodPressureService) Delete(ctx context.Context, date time.Time, version int) error {
	path := fmt.Sprintf(
		"/bloodpressure-service/bloodpressure/%s/%d",
		date.Format("2006-01-02"),
		version,
	)
	return sendEmpty(ctx, s.client, http.MethodDelete, path)
}
