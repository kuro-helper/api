package handler

import (
	"encoding/json"
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"kurohelperservice/usecase/usergameplan"
	"testing"
	"time"
)

func TestToPlanInputs(t *testing.T) {
	start, end, invalid := "2026-12-11", "2026-12-31", "2026-02-30"
	inputs, err := toPlanInputs([]dto.UserGamePlanChange{
		{Mode: "create", GameErogsID: 4, PlannedStartDate: &start, PlannedEndDate: &end, SortOrder: 2, Note: "備註"},
		{Mode: "update", ID: 8},
		{Mode: "delete", ID: 9, PlannedStartDate: &invalid},
	})
	if err != nil || len(inputs) != 3 {
		t.Fatalf("inputs = %#v, err = %v", inputs, err)
	}
	if inputs[0].Mode != usergameplan.PlanModeCreate || inputs[0].GameErogsID != 4 || inputs[0].PlannedStartDate.Format(time.DateOnly) != start || inputs[0].PlannedEndDate.Format(time.DateOnly) != end || inputs[0].SortOrder != 2 || inputs[0].Note != "備註" {
		t.Fatalf("unexpected create: %#v", inputs[0])
	}
	if inputs[1].ID != 8 || inputs[1].PlannedStartDate != nil || inputs[1].PlannedEndDate != nil {
		t.Fatalf("unexpected update: %#v", inputs[1])
	}
	if inputs[2].Mode != usergameplan.PlanModeDelete || inputs[2].ID != 9 || inputs[2].PlannedStartDate != nil {
		t.Fatalf("unexpected delete: %#v", inputs[2])
	}
	for _, value := range []string{"2026-02-30", "2026-12-11T00:00:00Z", ""} {
		if _, err := toPlanInputs([]dto.UserGamePlanChange{{Mode: "create", PlannedStartDate: &value}}); err == nil {
			t.Errorf("accepted invalid date %q", value)
		}
	}
}

func TestToPlanDateResponse(t *testing.T) {
	if toPlanDateResponse(nil) != nil {
		t.Fatal("nil date must remain nil")
	}
	date := time.Date(2026, 12, 20, 1, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	if got := toPlanDateResponse(&date); got == nil || *got != "2026-12-20" {
		t.Fatalf("unexpected date: %v", got)
	}
}

func TestToUserGamePlansResponse(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		for _, plans := range [][]db.UserGamePlan{nil, {}} {
			encoded, err := json.Marshal(toUserGamePlansResponse(plans))
			if err != nil || string(encoded) != "[]" {
				t.Fatalf("got %s, %v", encoded, err)
			}
		}
	})
	t.Run("dates and game relations", func(t *testing.T) {
		date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
		plans := []db.UserGamePlan{
			{ID: 2, GameErogsID: 10, PlannedStartDate: &date, SortOrder: 3, Note: "備註", CreatedAt: date, UpdatedAt: date,
				GameErogs: &db.GameErogs{ID: 10, Name: "遊戲", GameImageURL: " fallback.jpg ", BrandErogs: &db.BrandErogs{ID: 4, Name: "品牌"}}},
			{ID: 1, GameErogsID: 20},
		}
		got := toUserGamePlansResponse(plans)
		if len(got) != 2 || got[0].ID != 2 || got[1].ID != 1 {
			t.Fatal("order changed")
		}
		item := got[0]
		if item.GameErogsID != 10 || item.SortOrder != 3 || item.Note != "備註" || !item.CreatedAt.Equal(date) || !item.UpdatedAt.Equal(date) {
			t.Fatalf("incorrect fields: %#v", item)
		}
		if item.PlannedStartDate == nil || *item.PlannedStartDate != "2026-12-20" || item.PlannedEndDate != nil {
			t.Fatal("incorrect dates")
		}
		if item.GameErogs == nil || item.GameErogs.Image != "fallback.jpg" || !item.GameErogs.ImageFromGame || item.GameErogs.BrandErogs == nil || item.GameErogs.BrandErogs.Name != "品牌" {
			t.Fatal("incorrect game relations")
		}
		if got[1].GameErogs != nil {
			t.Fatal("unexpected game relation")
		}
		encoded, err := json.Marshal(got[1])
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"plannedStartDate", "plannedEndDate"} {
			if value, ok := fields[name]; !ok || value != nil {
				t.Fatalf("%s must be explicit null", name)
			}
		}
	})
}
