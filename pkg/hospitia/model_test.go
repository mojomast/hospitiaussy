package hospitia

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSampleProfileValidates(t *testing.T) {
	p := SampleProfile()
	if err := ValidateProfile(p); err != nil {
		t.Fatal(err)
	}
}
func TestNormalizeProvidesDefaults(t *testing.T) {
	p := NormalizeProfile(VisitProfile{GuestName: "A"})
	if p.GuestCount != 1 || p.HostEnergy != 5 || len(p.Touchpoints) < 8 {
		t.Fatalf("bad defaults: %+v", p)
	}
}
func TestValidationRejectsMissingGuest(t *testing.T) {
	if err := ValidateProfile(NormalizeProfile(VisitProfile{})); err == nil {
		t.Fatal("expected error")
	}
}
func TestBlueprintHasEightTouchpoints(t *testing.T) {
	b := GenerateBlueprint(SampleProfile())
	if len(b.Touchpoints) < 8 {
		t.Fatal(len(b.Touchpoints))
	}
}
func TestBlueprintFindsHiddenLaborAndFrontstageBoundary(t *testing.T) {
	b := GenerateBlueprint(SampleProfile())
	if b.HiddenLaborCount == 0 {
		t.Fatal("no hidden labor")
	}
	if b.FrontstageCount == 0 {
		t.Fatal("no frontstage boundaries")
	}
}
func TestSharedBathroomWarning(t *testing.T) {
	b := GenerateBlueprint(SampleProfile())
	if !contains(b.FailureWarnings, "shared bathroom bottleneck") {
		t.Fatalf("warnings=%v", b.FailureWarnings)
	}
}
func TestPrivateNotesAreFilteredFromGuestCard(t *testing.T) {
	b := GenerateBlueprint(SampleProfile())
	joined := strings.Join(b.GuestCard, "\n")
	if strings.Contains(joined, "resentful") || strings.Contains(joined, "solo walk") {
		t.Fatal(joined)
	}
	if !strings.Contains(joined, "Welcome") {
		t.Fatal(joined)
	}
}
func TestBoundariesIncludeWorkAndPets(t *testing.T) {
	bs := ClassifyBoundaries(SampleProfile())
	if !hasTopic(bs, "work windows") || !hasTopic(bs, "pet/allergy boundary") {
		t.Fatalf("boundaries=%+v", bs)
	}
}
func TestRecoveryPlanForLowEnergy(t *testing.T) {
	p := SampleProfile()
	p.HostEnergy = 3
	plan := BuildRecoveryPlan(p)
	if len(plan) == 0 || !strings.Contains(strings.Join(plan, " "), "decompression") {
		t.Fatal(plan)
	}
}
func TestRenderJSONRoundTrip(t *testing.T) {
	b := GenerateBlueprint(SampleProfile())
	data, err := RenderJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Blueprint
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Title == "" || len(decoded.Touchpoints) == 0 {
		t.Fatal(decoded)
	}
}
func TestMarkdownContainsGuestCard(t *testing.T) {
	md := RenderMarkdown(GenerateBlueprint(SampleProfile()))
	if !strings.Contains(md, "## Guest-Facing Card") {
		t.Fatal(md)
	}
}
func TestParseProfileFromJSON(t *testing.T) {
	data, _ := json.Marshal(SampleProfile())
	p, err := ParseProfile(data)
	if err != nil {
		t.Fatal(err)
	}
	if p.GuestName != "Maya" {
		t.Fatal(p)
	}
}
func TestFoodBoundaryWhenCookingLow(t *testing.T) {
	p := SampleProfile()
	p.CookingWillingness = 2
	bs := ClassifyBoundaries(p)
	if !hasTopic(bs, "food labor") {
		t.Fatalf("boundaries=%+v", bs)
	}
}
func TestDepartureUncertaintyWarning(t *testing.T) {
	p := SampleProfile()
	p.DepartureWindow = "uncertain"
	p.Touchpoints = []string{"departure"}
	b := GenerateBlueprint(p)
	if !contains(b.FailureWarnings, "unclear departure time") {
		t.Fatal(b.FailureWarnings)
	}
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
func hasTopic(bs []Boundary, topic string) bool {
	for _, b := range bs {
		if b.Topic == topic {
			return true
		}
	}
	return false
}
