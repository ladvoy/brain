package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ladvoy/brain/internal/model"
)

func TestToGenFactKeepsPortraitFields(t *testing.T) {
	from := time.Date(2025, 3, 12, 15, 0, 0, 0, time.UTC)
	author := "rose"
	rev := "P6M"
	f := model.Fact{
		FactRef:    "f_fred_health",
		Text:       "Fred has a chronic condition watched by a urologist.",
		Author:     &author,
		Status:     "confirmed",
		Source:     model.Source{Type: "document", Ref: "discharge", Date: "2025-03-12", Note: "quarterly"},
		TimeFrom:   &from,
		Revalidate: &rev,
		Groups:     []string{"health"},
		Visibility: &model.Visibility{Mode: "role", Role: "adults"},
		Core:       []string{"health"},
		Keys:       []string{"urologist"},
		Interpretation: []model.InterpretationRule{{
			When: map[string]any{"role": "children"},
			Text: "be nearby",
		}},
		Disclosure: &model.DisclosureRule{
			Until: "2030-01-01", Then: model.Visibility{Mode: "everyone"}, Meanwhile: "ask them",
		},
	}

	raw, err := json.Marshal(toGenFact(f))
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"time", "disclosure", "keys", "core", "groups", "interpretation", "visibility", "revalidate"} {
		if wire[key] == nil {
			t.Fatalf("response dropped %s: %s", key, raw)
		}
	}
	src, _ := wire["source"].(map[string]any)
	if src["date"] != "2025-03-12" || src["note"] != "quarterly" {
		t.Fatalf("source: %#v", src)
	}

	patched := model.Fact{FactRef: f.FactRef, Text: "old", Status: "pending"}
	applyFactPatch(&patched, wire)
	if patched.Text != f.Text || patched.Author == nil || *patched.Author != "rose" {
		t.Fatalf("text/author: %+v", patched)
	}
	if patched.TimeFrom == nil || patched.TimeFrom.Format("2006-01-02") != "2025-03-12" {
		t.Fatalf("time: %v", patched.TimeFrom)
	}
	if patched.Disclosure == nil || patched.Disclosure.Until != "2030-01-01" || patched.Disclosure.Meanwhile != "ask them" {
		t.Fatalf("disclosure: %+v", patched.Disclosure)
	}
	if len(patched.Keys) != 1 || patched.Keys[0] != "urologist" || len(patched.Core) != 1 {
		t.Fatalf("keys/core: %+v %+v", patched.Keys, patched.Core)
	}
	if patched.Source.Ref != "discharge" || patched.Source.Date != "2025-03-12" {
		t.Fatalf("source patch: %+v", patched.Source)
	}
	if patched.Revalidate == nil || *patched.Revalidate != "P6M" {
		t.Fatalf("revalidate: %v", patched.Revalidate)
	}
}

func TestPortraitCardFoldsSpecLevelDefaults(t *testing.T) {
	raw := []byte(`{
		"slug": "kawasaki", "type": "object", "name": "Hunter's Kawasaki",
		"visibility": {"mode": "everyone"},
		"facts": []
	}`)
	var card model.PortraitCard
	if err := json.Unmarshal(raw, &card); err != nil {
		t.Fatal(err)
	}
	vis, _ := card.Defaults["visibility"].(map[string]any)
	if vis["mode"] != "everyone" {
		t.Fatalf("defaults.visibility=%v", card.Defaults["visibility"])
	}
	out, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(out, &wire); err != nil {
		t.Fatal(err)
	}
	if _, ok := wire["defaults"]; ok {
		t.Fatalf("export must not emit defaults blob: %s", out)
	}
	got, _ := wire["visibility"].(map[string]any)
	if got["mode"] != "everyone" {
		t.Fatalf("export visibility=%v", wire["visibility"])
	}
	if wire["type"] != "object" {
		t.Fatalf("type=%v", wire["type"])
	}
}
