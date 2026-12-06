package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "slo-forge"
const ProjectName = "SLO Forge"
const ProjectTagline = "Error budgets that page you before your users do"
const ProjectDescription = "Track service-level objectives, burn down error budget, and surface the services that need attention first."
const ResourceName = "SLO"

var Actions = []Action{
	{Key: "record_good", Label: "Good"},
	{Key: "record_bad", Label: "Bad"},
	{Key: "reset_window", Label: "Reset"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout-api", Owner: "payments", Fields: map[string]any{"target": 99.9, "windowDays": 30, "good": 43180, "total": 43200}},
		{Name: "search-api", Owner: "discovery", Fields: map[string]any{"target": 99.5, "windowDays": 30, "good": 42900, "total": 43200}},
		{Name: "ledger-worker", Owner: "payments", Fields: map[string]any{"target": 99.0, "windowDays": 30, "good": 42000, "total": 43200}},
	}
}

func Defaults(it *Item) {
	if Num(it, "target") == 0 {
		SetNum(it, "target", 99.9)
	}
	if Num(it, "windowDays") == 0 {
		SetNum(it, "windowDays", 30)
	}
	if Num(it, "total") == 0 {
		SetNum(it, "total", 10000)
	}
}

func Evaluate(it *Item) error {
	target := Num(it, "target")
	if target <= 0 || target >= 100 {
		return fmt.Errorf("target must be between 0 and 100")
	}
	total := Num(it, "total")
	if total <= 0 {
		total = 10000
		SetNum(it, "total", total)
	}
	good := Clamp(Num(it, "good"), 0, total)
	SetNum(it, "good", good)
	avail := good / total * 100
	budget := 100.0
	if target < 100 {
		budget = 100 - ((100 - avail) / (100 - target) * 100)
	}
	budget = Clamp(budget, 0, 100)
	SetNum(it, "availability", Round(avail, 3))
	SetNum(it, "errorBudgetRemaining", Round(budget, 2))
	it.Score = Round(budget, 2)
	switch {
	case budget <= 0:
		it.Status = "EXHAUSTED"
	case budget < 25:
		it.Status = "AT_RISK"
	default:
		it.Status = "HEALTHY"
	}
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "record_good":
		SetNum(it, "good", Num(it, "good")+1)
		SetNum(it, "total", Num(it, "total")+1)
		return "good event recorded", nil
	case "record_bad":
		SetNum(it, "total", Num(it, "total")+1)
		return "bad event recorded", nil
	case "reset_window":
		SetNum(it, "good", Num(it, "total"))
		return "error budget reset", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	if rand.Float64() < 0.75 {
		SetNum(it, "good", Num(it, "good")+1)
	}
	SetNum(it, "total", Num(it, "total")+1)
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Status]++
	}
	for k, v := range counts {
		out[k] = v
	}
	return out
}
