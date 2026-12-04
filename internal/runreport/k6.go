package runreport

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

const (
	searchRequestName = "GET /search"
	timeoutErrorCode  = "1050"
)

// Request is one search the load generator sent: when it ended, how long it took, its HTTP
// status (0 when no response came) and its k6 error code (1050 for a timeout).
type Request struct {
	At        time.Time
	Duration  time.Duration
	Status    int
	ErrorCode string
}

// Succeeded reports whether the search was answered with HTTP 200.
func (request Request) Succeeded() bool {
	return request.Status == 200
}

// TimedOut reports whether the search ran out of time.
func (request Request) TimedOut() bool {
	return request.ErrorCode == timeoutErrorCode
}

// ClientSample is the number of k6 clients at one moment.
type ClientSample struct {
	At      time.Time
	Clients int
}

// K6Samples holds the searches and the client counts of a k6-<step>-raw.csv.gz.
type K6Samples struct {
	Requests []Request
	Clients  []ClientSample
}

// ParseK6Raw reads the CSV output of k6 written with millisecond times (K6_CSV_TIME_FORMAT=
// unix_milli): every http_req_duration row of GET /search outside setup, and every vus row.
func ParseK6Raw(reader io.Reader) (K6Samples, error) {
	rows := csv.NewReader(reader)
	rows.FieldsPerRecord = -1
	header, err := rows.Read()
	if err != nil {
		return K6Samples{}, fmt.Errorf("read the k6 header: %w", err)
	}
	columns := columnIndex(header)
	samples := K6Samples{Requests: []Request{}, Clients: []ClientSample{}}
	for {
		row, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return samples, nil
		}
		if err != nil {
			return samples, fmt.Errorf("read a k6 row: %w", err)
		}
		samples.add(columns, row)
	}
}

type k6Columns map[string]int

func columnIndex(header []string) k6Columns {
	columns := k6Columns{}
	for position, name := range header {
		columns[name] = position
	}
	return columns
}

func (columns k6Columns) value(row []string, name string) string {
	position, found := columns[name]
	if !found || position >= len(row) {
		return ""
	}
	return row[position]
}

func (samples *K6Samples) add(columns k6Columns, row []string) {
	milliseconds, err := strconv.ParseInt(columns.value(row, "timestamp"), 10, 64)
	if err != nil {
		return
	}
	at := time.UnixMilli(milliseconds).UTC()
	value, _ := strconv.ParseFloat(columns.value(row, "metric_value"), 64)
	switch columns.value(row, "metric_name") {
	case "vus":
		samples.Clients = append(samples.Clients, ClientSample{At: at, Clients: int(value)})
	case "http_req_duration":
		if columns.value(row, "name") != searchRequestName || columns.value(row, "group") != "" {
			return
		}
		status, _ := strconv.Atoi(columns.value(row, "status"))
		samples.Requests = append(samples.Requests, Request{At: at, Duration: time.Duration(value * float64(time.Millisecond)),
			Status: status, ErrorCode: columns.value(row, "error_code")})
	}
}
