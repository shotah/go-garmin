package garmin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBloodPressureGetRangeSameDay(t *testing.T) {
	body := `{"from":"2026-07-15","until":"2026-07-15","measurementSummaries":[{"startDate":"2026-07-15","endDate":"2026-07-15","numOfMeasurements":1,"measurements":[{"version":2,"systolic":118,"diastolic":76,"sourceType":"INDEX_BPM"}]}],"categoryStats":null}`
	client := testAuthedClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/bloodpressure-service/bloodpressure/range/2026-07-15/2026-07-15" {
			t.Errorf("path = %s", r.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	day := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	bp, err := client.BloodPressure.GetRange(context.Background(), day, day)
	if err != nil {
		t.Fatal(err)
	}
	if bp.From != "2026-07-15" || len(bp.MeasurementSummaries) != 1 {
		t.Fatalf("bp=%+v", bp)
	}
	if got := bp.MeasurementSummaries[0].Measurements[0].SourceType; got != "INDEX_BPM" {
		t.Errorf("sourceType = %q, want INDEX_BPM", got)
	}
}

func TestBloodPressureGetDailyLastArrayOrWrap(t *testing.T) {
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	t.Run("array", func(t *testing.T) {
		body := `[{"version":3,"systolic":121,"diastolic":79,"sourceType":"INDEX_BPM"}]`
		client := testAuthedClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/bloodpressure-service/bloodpressure/daily/last/2026-07-01/2026-07-15" {
				t.Errorf("path = %s", r.URL.Path)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		}))
		got, err := client.BloodPressure.GetDailyLast(context.Background(), start, end)
		if err != nil || len(got.Entries) != 1 || got.Entries[0].Systolic != 121 {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})

	t.Run("wrap", func(t *testing.T) {
		body := `{"measurements":[{"version":4,"systolic":119,"diastolic":77}]}`
		var wrap BloodPressureDailyLast
		if err := json.Unmarshal([]byte(body), &wrap); err != nil || len(wrap.Entries) != 1 || wrap.Entries[0].Version != 4 {
			t.Fatalf("wrap=%+v err=%v", wrap, err)
		}
	})
}

func TestBloodPressureGetWeeklyRangePath(t *testing.T) {
	start := time.Date(2025, 7, 17, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	body := `{"from":"2025-07-17","until":"2026-07-15","measurementSummaries":[],"categoryStats":null}`
	client := testAuthedClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		want := "/bloodpressure-service/bloodpressure/weeklyRange/2025-07-17/2026-07-15"
		if r.URL.Path != want {
			t.Errorf("path = %s, want %s", r.URL.Path, want)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	bp, err := client.BloodPressure.GetWeekly(context.Background(), start, end)
	if err != nil || bp.Until != "2026-07-15" {
		t.Fatalf("bp=%+v err=%v", bp, err)
	}
}

func TestBloodPressureGetCategories(t *testing.T) {
	body := `{"defaultMeasurementCategories":[{"category":"NORMAL"}],"countryMeasurementCategories":[]}`
	client := testAuthedClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/bloodpressure-service/bloodpressure/category/level" {
			t.Errorf("path = %s", r.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	got, err := client.BloodPressure.GetCategories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got.DefaultMeasurementCategories), "NORMAL") {
		t.Fatalf("categories=%s", got.DefaultMeasurementCategories)
	}
	if got.RawJSON() == nil {
		t.Fatal("expected RawJSON")
	}
}
