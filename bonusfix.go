package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// currentBonusWeekOnly trims the bonus metadata response to the current bonus week.
//
// appie-go's GetBonusProducts collects categories from every period in the metadata,
// but queries them with today's date. From Friday on, AH also publishes next week's
// period; a category that only exists next week then returns 404 and the whole call
// fails (the tool falls back to the ~14 spotlight deals).
// ponytail: response patch instead of forking appie-go; drop once upstream uses only Periods[0].
// Ceiling: our tools never look ahead to next week's bonus; add that by removing this patch.
type currentBonusWeekOnly struct{ base http.RoundTripper }

func (t currentBonusWeekOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil || resp.StatusCode != http.StatusOK || !strings.HasSuffix(req.URL.Path, "/bonuspage/v3/metadata") {
		return resp, err
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("read bonus metadata: %w", err)
	}
	body, err = trimToFirstPeriod(body)
	if err != nil {
		return nil, err
	}
	resp.Header.Del("Content-Encoding")
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	return resp, nil
}

// trimToFirstPeriod keeps only periods[0] in a bonus metadata JSON document.
func trimToFirstPeriod(body []byte) ([]byte, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse bonus metadata: %w", err)
	}
	var periods []json.RawMessage
	if err := json.Unmarshal(doc["periods"], &periods); err != nil {
		return nil, fmt.Errorf("parse bonus periods: %w", err)
	}
	if len(periods) <= 1 {
		return body, nil
	}
	first, _ := json.Marshal(periods[:1])
	doc["periods"] = first
	return json.Marshal(doc)
}
