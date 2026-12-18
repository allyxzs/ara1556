package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type Row struct {
	Title  string  `json:"title"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Bar    float64 `json:"bar"`
}
type Summary struct {
	Score     int      `json:"score"`
	Headline  string   `json:"headline"`
	KPIValues []string `json:"kpi_values"`
	Rows      []Row    `json:"rows"`
	Warnings  []string `json:"warnings"`
}
type Channel struct {
	Name       string  `json:"name"`
	Signatures float64 `json:"signatures"`
	DailyRate  float64 `json:"daily_rate"`
}
type TrackRequest struct {
	Goal     float64   `json:"goal"`
	DaysLeft float64   `json:"days_left"`
	Channels []Channel `json:"channels"`
}

const exampleJSON = `{"goal": 5000, "days_left": 20, "channels": [{"name": "Street stalls", "signatures": 1240, "daily_rate": 85}, {"name": "Online form", "signatures": 2310, "daily_rate": 160}, {"name": "Campus", "signatures": 640, "daily_rate": 45}]}`

func DemoInput() TrackRequest {
	var r TrackRequest
	_ = json.Unmarshal([]byte(exampleJSON), &r)
	return r
}
func clampScore(x float64) int {
	if x < 0 { return 0 }
	if x > 100 { return 100 }
	return int(math.Round(x))
}
func Analyze(req TrackRequest) (Summary, error) {
	if req.Goal <= 0 { return Summary{}, fmt.Errorf("goal must be positive") }
	if len(req.Channels) == 0 { return Summary{}, fmt.Errorf("at least one channel required") }
	var total, daily float64
	rows := []Row{}
	for _, c := range req.Channels {
		if c.Name == "" || c.Signatures < 0 || c.DailyRate < 0 {
			return Summary{}, fmt.Errorf("channel needs name and non-negative numbers")
		}
		total += c.Signatures
		daily += c.DailyRate
	}
	for _, c := range req.Channels {
		share := 0.0
		if total > 0 { share = c.Signatures / total * 100 }
		status := "ok"
		if c.DailyRate == 0 && total < req.Goal { status = "warn" }
		rows = append(rows, Row{Title: c.Name,
			Detail: fmt.Sprintf("%.0f signatures · %.0f/day · %.1f%% of total", c.Signatures, c.DailyRate, share),
			Status: status, Bar: share})
	}
	remaining := math.Max(0, req.Goal-total)
	progress := total / req.Goal * 100
	daysToGoal := 0.0
	if remaining > 0 && daily > 0 { daysToGoal = math.Ceil(remaining / daily) }
	warnings := []string{}
	if remaining > 0 && daily == 0 { warnings = append(warnings, "no daily collection rate: goal will not be reached") }
	if req.DaysLeft > 0 && remaining > 0 && daysToGoal > req.DaysLeft {
		warnings = append(warnings, fmt.Sprintf("at %.0f/day the goal takes %.0f days, past the %.0f days left", daily, daysToGoal, req.DaysLeft))
	}
	if remaining == 0 { warnings = append(warnings, "goal reached") }
	return Summary{Score: clampScore(progress), Headline: fmt.Sprintf("%.1f%%", progress),
		KPIValues: []string{fmt.Sprintf("%.0f", total), fmt.Sprintf("%.0f", req.Goal),
			fmt.Sprintf("%.0f", remaining), fmt.Sprintf("%.0f", daysToGoal)},
		Rows: rows, Warnings: warnings}, nil
}
func Demo() Summary { s, _ := Analyze(DemoInput()); return s }
