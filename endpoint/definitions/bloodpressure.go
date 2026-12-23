package definitions

import (
	"context"
	"fmt"
	"reflect"

	"github.com/shotah/go-garmin/endpoint"
	"github.com/shotah/go-garmin/garmin"
)

var bloodPressureLogBodyConfig = &endpoint.BodyConfig{
	Type: reflect.TypeFor[garmin.BloodPressureLogRequest](),
	Description: `JSON object to log a blood pressure reading. Required fields: measurementTimestampLocal, measurementTimestampGMT, systolic, diastolic, pulse.

- measurementTimestampLocal (string): Local timestamp, e.g. "2026-07-15T12:00:00.000"
- measurementTimestampGMT (string): GMT timestamp, e.g. "2026-07-15T19:00:00.000"
- systolic (number): Systolic pressure
- diastolic (number): Diastolic pressure
- pulse (number): Pulse rate
- sourceType (string, optional): Defaults to "MANUAL"
- notes (string, optional): Free-form notes

The live Connect API expects POST.`,
	Example: `{
  "measurementTimestampLocal": "2026-07-15T12:00:00.000",
  "measurementTimestampGMT": "2026-07-15T19:00:00.000",
  "systolic": 120,
  "diastolic": 80,
  "pulse": 60,
  "sourceType": "MANUAL"
}`,
}

const bloodPressureRangeDesc = "Optional date range (YYYY-MM-DD). Omit start and end for today; otherwise pass a range."

// BloodPressureEndpoints defines blood-pressure endpoints.
var BloodPressureEndpoints = []endpoint.Endpoint{
	{
		Name:       "GetBloodPressure",
		Service:    "BloodPressure",
		Cassette:   "bloodpressure",
		Path:       "/bloodpressure-service/bloodpressure/range/{start}/{end}",
		HTTPMethod: "GET",
		Params: []endpoint.Param{
			{Name: "range", Type: endpoint.ParamTypeDateRange, Required: false, Description: bloodPressureRangeDesc},
		},
		CLICommand:    "bp",
		CLISubcommand: "range",
		MCPTool:       "blood_pressure_get",
		Short:         "Cuff / BP readings for a date range",
		Long: "Index BPM cuff and manual BP: systolic, diastolic, pulse, category stats. " +
			"Omit start/end for today; otherwise pass a date range. " +
			"Use for 'blood pressure today', 'cuff reading', 'BP this week'.",
		Handler: func(ctx context.Context, c any, args *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			start, end := queryDateRange(args)
			return client.BloodPressure.GetRange(ctx, start, end)
		},
	},
	{
		Name:       "GetDailyLastBloodPressure",
		Service:    "BloodPressure",
		Cassette:   "none",
		Path:       "/bloodpressure-service/bloodpressure/daily/last/{start}/{end}",
		HTTPMethod: "GET",
		Params: []endpoint.Param{
			{Name: "range", Type: endpoint.ParamTypeDateRange, Required: false, Description: bloodPressureRangeDesc},
		},
		CLICommand:    "bp",
		CLISubcommand: "daily-last",
		MCPTool:       "blood_pressure_get_daily_last",
		Short:         "Last BP reading each day",
		Long: "Last Index BPM / manual blood pressure reading of each day. " +
			"Omit start/end for today; otherwise pass a date range. " +
			"Use for a daily BP chart. All readings: blood_pressure_get.",
		Handler: func(ctx context.Context, c any, args *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			start, end := queryDateRange(args)
			return client.BloodPressure.GetDailyLast(ctx, start, end)
		},
	},
	{
		Name:       "GetWeeklyBloodPressure",
		Service:    "BloodPressure",
		Cassette:   "none",
		Path:       "/bloodpressure-service/bloodpressure/weeklyRange/{start}/{end}",
		HTTPMethod: "GET",
		Params: []endpoint.Param{
			{Name: "range", Type: endpoint.ParamTypeDateRange, Required: false, Description: bloodPressureRangeDesc + " Connect weeklyRange expects 364 days inclusive."},
		},
		CLICommand:    "bp",
		CLISubcommand: "weekly",
		MCPTool:       "blood_pressure_get_weekly",
		Short:         "Weekly BP aggregates",
		Long: "Weekly blood pressure aggregates over a date range. " +
			"Omit start/end for today; otherwise pass a date range. Connect weeklyRange expects 364 days inclusive. " +
			"Recent cuff readings: blood_pressure_get.",
		Handler: func(ctx context.Context, c any, args *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			start, end := queryDateRange(args)
			return client.BloodPressure.GetWeekly(ctx, start, end)
		},
	},
	{
		Name:          "GetBloodPressureCategories",
		Service:       "BloodPressure",
		Cassette:      "none",
		Path:          "/bloodpressure-service/bloodpressure/category/level",
		HTTPMethod:    "GET",
		CLICommand:    "bp",
		CLISubcommand: "categories",
		MCPTool:       "blood_pressure_get_categories",
		Short:         "BP category limits",
		Long: "Systolic/diastolic limits Garmin uses to classify BP readings (default and per country). " +
			"Use for 'what counts as high blood pressure'. Actual cuff readings: blood_pressure_get.",
		Handler: func(ctx context.Context, c any, _ *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			return client.BloodPressure.GetCategories(ctx)
		},
	},
	{
		Name:          "LogBloodPressure",
		Service:       "BloodPressure",
		Cassette:      "none",
		Path:          "/bloodpressure-service/bloodpressure",
		HTTPMethod:    "POST",
		Body:          bloodPressureLogBodyConfig,
		CLICommand:    "bp",
		CLISubcommand: "log",
		MCPTool:       "blood_pressure_log",
		Short:         "Log a BP reading",
		Long: "Log manual systolic/diastolic/pulse to Connect via JSON body. " +
			"Use for 'log blood pressure'. --file, --json, or stdin; live API uses POST.",
		Handler: func(ctx context.Context, c any, args *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			req, ok := args.Body.(*garmin.BloodPressureLogRequest)
			if !ok {
				return nil, fmt.Errorf("invalid blood pressure log body type: %T", args.Body)
			}
			return client.BloodPressure.Log(ctx, req)
		},
	},
	{
		Name:       "DeleteBloodPressure",
		Service:    "BloodPressure",
		Cassette:   "none",
		Path:       "/bloodpressure-service/bloodpressure/{date}/{version}",
		HTTPMethod: "DELETE",
		Params: []endpoint.Param{
			{Name: "date", Type: endpoint.ParamTypeDate, Required: true, Description: "Calendar date of the measurement (YYYY-MM-DD)"},
			{Name: "version", Type: endpoint.ParamTypeInt, Required: true, Description: "Measurement version ID to delete"},
		},
		CLICommand:    "bp",
		CLISubcommand: "delete",
		MCPTool:       "blood_pressure_delete",
		Short:         "Remove a BP entry",
		Long: "Delete one blood pressure measurement by calendar date and version ID from blood_pressure_get. " +
			"Use when correcting logged BP — irreversible.",
		Handler: func(ctx context.Context, c any, args *endpoint.HandlerArgs) (any, error) {
			client, ok := c.(*garmin.Client)
			if !ok {
				return nil, fmt.Errorf("handler received invalid client type: %T, expected *garmin.Client", c)
			}
			if err := client.BloodPressure.Delete(ctx, args.Date("date"), args.Int("version")); err != nil {
				return nil, err
			}
			return map[string]string{"status": "success"}, nil
		},
	},
}
