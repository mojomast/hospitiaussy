package hospitia

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type VisitProfile struct {
	GuestName          string   `json:"guest_name"`
	Relationship       string   `json:"relationship"`
	GuestCount         int      `json:"guest_count"`
	Nights             int      `json:"nights"`
	DayVisit           bool     `json:"day_visit"`
	ArrivalWindow      string   `json:"arrival_window"`
	DepartureWindow    string   `json:"departure_window"`
	Occasion           string   `json:"occasion"`
	PriorFriction      []string `json:"prior_friction"`
	WorkWindows        []string `json:"work_windows"`
	QuietHours         string   `json:"quiet_hours"`
	SharedBathroom     bool     `json:"shared_bathroom"`
	Pets               []string `json:"pets"`
	Allergies          []string `json:"allergies"`
	FoodLimits         []string `json:"food_limits"`
	AccessibilityNeeds []string `json:"accessibility_needs"`
	TransitNeeds       []string `json:"transit_needs"`
	HostEnergy         int      `json:"host_energy"`
	CookingWillingness int      `json:"cooking_willingness"`
	CleanupTolerance   int      `json:"cleanup_tolerance"`
	PrivateTimeNeeded  int      `json:"private_time_needed"`
	NonNegotiables     []string `json:"non_negotiables"`
	Touchpoints        []string `json:"touchpoints"`
	PrivateHostNotes   []string `json:"private_host_notes"`
}

type Boundary struct {
	Kind       string `json:"kind"`
	Topic      string `json:"topic"`
	Frontstage bool   `json:"frontstage"`
	Script     string `json:"script"`
	Reason     string `json:"reason"`
}

type Touchpoint struct {
	Name        string   `json:"name"`
	GuestAction string   `json:"guest_action"`
	Frontstage  string   `json:"frontstage_action"`
	Backstage   []string `json:"backstage_prep"`
	Evidence    []string `json:"physical_evidence"`
	Dependency  string   `json:"dependency"`
	FailureMode string   `json:"failure_mode"`
	Visibility  string   `json:"boundary_visibility"`
	EnergyCost  int      `json:"energy_cost"`
}

type Blueprint struct {
	Title            string       `json:"title"`
	Summary          string       `json:"summary"`
	Touchpoints      []Touchpoint `json:"touchpoints"`
	Boundaries       []Boundary   `json:"boundaries"`
	Artifacts        []string     `json:"artifacts"`
	FailureWarnings  []string     `json:"failure_warnings"`
	RecoveryPlan     []string     `json:"recovery_plan"`
	GuestCard        []string     `json:"guest_card"`
	PrivateHostNotes []string     `json:"private_host_notes"`
	HiddenLaborCount int          `json:"hidden_labor_count"`
	FrontstageCount  int          `json:"frontstage_boundary_count"`
}

var defaultTouchpoints = []string{"arrival", "tour", "keys", "towels", "meals", "bathroom", "downtime", "bedtime", "morning", "departure"}

func SampleProfile() VisitProfile {
	return VisitProfile{
		GuestName: "Maya", Relationship: "cousin", GuestCount: 1, Nights: 3,
		ArrivalWindow: "Friday evening", DepartureWindow: "Monday morning", Occasion: "family visit",
		PriorFriction: []string{"unclear breakfast expectations"},
		WorkWindows:   []string{"Saturday 2-4pm video call"}, QuietHours: "after 10pm", SharedBathroom: true,
		Pets: []string{"cat"}, Allergies: []string{"cat dander sensitivity"}, FoodLimits: []string{"vegetarian breakfasts"},
		TransitNeeds: []string{"bus card", "parking rules"}, HostEnergy: 4, CookingWillingness: 3, CleanupTolerance: 4, PrivateTimeNeeded: 8,
		NonNegotiables:   []string{"cat stays out of guest room", "host work call is uninterrupted"},
		Touchpoints:      defaultTouchpoints,
		PrivateHostNotes: []string{"I get resentful if breakfast becomes a restaurant shift", "Need solo walk after dinner"},
	}
}

func ParseProfile(data []byte) (VisitProfile, error) {
	var p VisitProfile
	if err := json.Unmarshal(data, &p); err != nil {
		return p, err
	}
	return NormalizeProfile(p), ValidateProfile(NormalizeProfile(p))
}

func NormalizeProfile(p VisitProfile) VisitProfile {
	if p.GuestCount <= 0 {
		p.GuestCount = 1
	}
	if p.HostEnergy == 0 {
		p.HostEnergy = 5
	}
	if p.CookingWillingness == 0 {
		p.CookingWillingness = 5
	}
	if p.CleanupTolerance == 0 {
		p.CleanupTolerance = 5
	}
	if p.Touchpoints == nil || len(p.Touchpoints) == 0 {
		p.Touchpoints = append([]string{}, defaultTouchpoints...)
	}
	if p.QuietHours == "" {
		p.QuietHours = "after 10pm"
	}
	return p
}

func ValidateProfile(p VisitProfile) error {
	if strings.TrimSpace(p.GuestName) == "" {
		return errors.New("guest_name is required")
	}
	if p.GuestCount < 1 {
		return errors.New("guest_count must be at least 1")
	}
	if p.Nights < 0 {
		return errors.New("nights cannot be negative")
	}
	if p.HostEnergy < 1 || p.HostEnergy > 10 {
		return errors.New("host_energy must be 1..10")
	}
	if p.CookingWillingness < 1 || p.CookingWillingness > 10 {
		return errors.New("cooking_willingness must be 1..10")
	}
	if p.CleanupTolerance < 1 || p.CleanupTolerance > 10 {
		return errors.New("cleanup_tolerance must be 1..10")
	}
	return nil
}

func GenerateBlueprint(input VisitProfile) Blueprint {
	p := NormalizeProfile(input)
	b := Blueprint{Title: fmt.Sprintf("Hospitia blueprint for %s", p.GuestName)}
	if p.Nights > 0 {
		b.Summary = fmt.Sprintf("%d-night hosting plan for %s (%s)", p.Nights, p.GuestName, p.Relationship)
	} else {
		b.Summary = fmt.Sprintf("day-visit hosting plan for %s (%s)", p.GuestName, p.Relationship)
	}
	b.Touchpoints = make([]Touchpoint, 0, len(p.Touchpoints))
	for _, name := range p.Touchpoints {
		tp := buildTouchpoint(strings.ToLower(strings.TrimSpace(name)), p)
		b.Touchpoints = append(b.Touchpoints, tp)
		if len(tp.Backstage) > 0 {
			b.HiddenLaborCount += len(tp.Backstage)
		}
		if tp.Visibility == "frontstage" {
			b.FrontstageCount++
		}
		if tp.FailureMode != "" && tp.FailureMode != "low" {
			b.FailureWarnings = appendUnique(b.FailureWarnings, tp.FailureMode)
		}
		b.Artifacts = append(b.Artifacts, tp.Evidence...)
	}
	b.Artifacts = uniqueSorted(b.Artifacts)
	b.Boundaries = ClassifyBoundaries(p)
	for _, bo := range b.Boundaries {
		if bo.Frontstage {
			b.FrontstageCount++
		}
	}
	b.RecoveryPlan = BuildRecoveryPlan(p)
	b.GuestCard = BuildGuestCard(p, b)
	b.PrivateHostNotes = append([]string{}, p.PrivateHostNotes...)
	if p.HostEnergy <= 4 {
		b.FailureWarnings = appendUnique(b.FailureWarnings, "host energy is limited; reduce invisible labor before adding hospitality extras")
	}
	return b
}

func buildTouchpoint(name string, p VisitProfile) Touchpoint {
	label := strings.Title(name)
	tp := Touchpoint{Name: label, GuestAction: "guest reaches " + label, Frontstage: "name the plan kindly", Dependency: "host confirms before visit", Visibility: "private", EnergyCost: 1}
	switch name {
	case "arrival":
		tp.GuestAction = "arrives during " + fallback(p.ArrivalWindow, "the agreed window")
		tp.Frontstage = "welcome, key/access explanation, bathroom and water orientation"
		tp.Backstage = []string{"clear entry path", "confirm arrival window", "prepare first-night essentials"}
		tp.Evidence = []string{"arrival note", "water glass", "charger location"}
		tp.FailureMode = "unclear arrival or building access creates first-hour stress"
		tp.Visibility = "frontstage"
		tp.EnergyCost = 2
	case "keys":
		tp.GuestAction = "uses spare key or entry code"
		tp.Frontstage = "explain key rule, return plan, and lock quirks"
		tp.Backstage = []string{"test spare key", "label key", "decide return spot"}
		tp.Evidence = []string{"key tag", "entry card"}
		tp.FailureMode = "missing key strands guest or forces host availability"
		tp.Visibility = "frontstage"
		tp.EnergyCost = 2
	case "meals", "food", "breakfast":
		tp.GuestAction = "finds food without guessing what is available"
		tp.Frontstage = scriptBreakfast(p)
		tp.Backstage = []string{"choose self-serve shelf", "label shared food", "set cooking boundary"}
		tp.Evidence = []string{"breakfast shelf", "food label", "snack basket"}
		tp.FailureMode = "hidden food labor and dietary guessing"
		tp.Visibility = "frontstage"
		tp.EnergyCost = costLow(p.CookingWillingness)
	case "bathroom":
		tp.GuestAction = "uses shared bathroom without bottleneck"
		tp.Frontstage = "name morning pinch points and towel location"
		tp.Backstage = []string{"stock toilet paper", "place towel basket", "plan shower timing"}
		tp.Evidence = []string{"towel basket", "bathroom timing note"}
		if p.SharedBathroom {
			tp.FailureMode = "shared bathroom bottleneck"
			tp.Visibility = "frontstage"
		}
		tp.EnergyCost = 3
	case "pets":
		tp.GuestAction = "knows pet rules and allergy boundaries"
		tp.Frontstage = scriptPets(p)
		tp.Backstage = []string{"clean pet area", "prepare door rule", "check allergy exposure"}
		tp.Evidence = []string{"pet boundary sign", "lint roller"}
		tp.FailureMode = "pet/allergy conflict"
		tp.Visibility = "frontstage"
		tp.EnergyCost = 3
	case "downtime", "private time":
		tp.GuestAction = "has acceptable solo/self-serve options"
		tp.Frontstage = "offer self-directed options and normalize alone time"
		tp.Backstage = []string{"identify host-alone block", "list walk/cafe/transit options"}
		tp.Evidence = []string{"neighborhood card", "transit card"}
		tp.FailureMode = "no private space or host recovery gap"
		tp.Visibility = "frontstage"
		tp.EnergyCost = costHigh(p.PrivateTimeNeeded)
	case "work", "calls":
		tp.GuestAction = "knows when host is unavailable"
		tp.Frontstage = scriptWork(p)
		tp.Backstage = []string{"protect work window", "set quiet workspace boundary"}
		tp.Evidence = []string{"work-call note", "quiet-hours card"}
		tp.FailureMode = "work-call conflict"
		tp.Visibility = "frontstage"
		tp.EnergyCost = 3
	case "bedtime", "quiet hours":
		tp.GuestAction = "understands sleep and noise expectations"
		tp.Frontstage = "share quiet hours as household rhythm, not punishment"
		tp.Backstage = []string{"prepare bedding", "choose light/noise plan"}
		tp.Evidence = []string{"bedding basket", "quiet-hours card"}
		tp.FailureMode = "sleep mismatch or awkward late-night expectations"
		tp.Visibility = "frontstage"
		tp.EnergyCost = 2
	case "departure":
		tp.GuestAction = "leaves with clear timing and key/linen expectations"
		tp.Frontstage = "confirm departure time and what to do with towels/key"
		tp.Backstage = []string{"block cleanup time", "decide laundry sequence"}
		tp.Evidence = []string{"departure checklist"}
		if p.DepartureWindow == "" || strings.Contains(strings.ToLower(p.DepartureWindow), "uncertain") {
			tp.FailureMode = "unclear departure time"
			tp.Visibility = "frontstage"
		}
		tp.EnergyCost = 3
	default:
		tp.GuestAction = "encounters " + label
		tp.Frontstage = "explain what is useful for the guest to know"
		tp.Backstage = []string{"prepare " + name}
		tp.Evidence = []string{name + " note"}
		tp.FailureMode = "low"
	}
	return tp
}

func ClassifyBoundaries(p VisitProfile) []Boundary {
	var out []Boundary
	for _, n := range p.NonNegotiables {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		out = append(out, Boundary{"hard", n, true, fmt.Sprintf("We are happy you are here; one household non-negotiable is that %s.", n), "named by host as non-negotiable"})
	}
	if len(p.WorkWindows) > 0 {
		out = append(out, Boundary{"hard", "work windows", true, scriptWork(p), "remote work needs predictable quiet"})
	}
	if p.QuietHours != "" {
		out = append(out, Boundary{"preference", "quiet hours", true, fmt.Sprintf("Our house gets quiet %s so everyone can sleep.", p.QuietHours), "sleep need becomes kinder when named early"})
	}
	if p.CookingWillingness <= 4 || len(p.FoodLimits) > 0 {
		out = append(out, Boundary{"preference", "food labor", true, scriptBreakfast(p), "self-serve food prevents hidden cooking labor"})
	}
	if p.PrivateTimeNeeded >= 7 || p.HostEnergy <= 4 {
		out = append(out, Boundary{"recovery", "host alone time", false, "Private host recovery need; do not put this raw note on the guest card.", "private capacity note should shape plan but not shame guest"})
	}
	if len(p.Pets) > 0 || len(p.Allergies) > 0 {
		out = append(out, Boundary{"hard", "pet/allergy boundary", true, scriptPets(p), "pet and allergy needs affect physical comfort"})
	}
	return out
}

func BuildRecoveryPlan(p VisitProfile) []string {
	plan := []string{}
	if p.PrivateTimeNeeded >= 7 || p.HostEnergy <= 4 {
		plan = append(plan, "Schedule a host-alone decompression block during the visit.")
	}
	if p.Nights >= 2 {
		plan = append(plan, "Block a cleanup window after departure instead of absorbing it socially.")
	}
	if p.CleanupTolerance <= 4 {
		plan = append(plan, "Use self-serve towel/linen return to reduce post-visit cleanup load.")
	}
	if len(plan) == 0 {
		plan = append(plan, "Reserve 30 minutes after departure to reset the room and close the visit deliberately.")
	}
	return plan
}

func BuildGuestCard(p VisitProfile, b Blueprint) []string {
	card := []string{fmt.Sprintf("Welcome %s — we are glad you are here.", p.GuestName)}
	if p.ArrivalWindow != "" {
		card = append(card, "Arrival: "+p.ArrivalWindow)
	}
	if p.DepartureWindow != "" {
		card = append(card, "Departure: "+p.DepartureWindow)
	}
	if p.QuietHours != "" {
		card = append(card, "Quiet hours: "+p.QuietHours)
	}
	for _, art := range b.Artifacts {
		if strings.Contains(art, "Wi-Fi") || strings.Contains(art, "wifi") {
			card = append(card, art)
		}
	}
	if len(p.WorkWindows) > 0 {
		card = append(card, "Host unavailable: "+strings.Join(p.WorkWindows, "; "))
	}
	if p.SharedBathroom {
		card = append(card, "Shared bathroom: morning timing matters; ask before long showers.")
	}
	if len(p.TransitNeeds) > 0 {
		card = append(card, "Transit/parking: "+strings.Join(p.TransitNeeds, ", "))
	}
	for _, bo := range b.Boundaries {
		if bo.Frontstage && bo.Script != "" {
			card = append(card, bo.Script)
		}
	}
	return uniquePreserve(card)
}

func RenderText(b Blueprint) string {
	var sb strings.Builder
	sb.WriteString(b.Title + "\n")
	sb.WriteString(strings.Repeat("=", len(b.Title)) + "\n\n")
	sb.WriteString(b.Summary + "\n\n")
	sb.WriteString("TOUCHPOINT BLUEPRINT\n")
	for _, tp := range b.Touchpoints {
		sb.WriteString(fmt.Sprintf("- %s: guest=%s | frontstage=%s | backstage=%s | evidence=%s | warning=%s\n", tp.Name, tp.GuestAction, tp.Frontstage, strings.Join(tp.Backstage, "; "), strings.Join(tp.Evidence, "; "), tp.FailureMode))
	}
	sb.WriteString("\nBOUNDARY SCRIPTS\n")
	for _, bo := range b.Boundaries {
		if bo.Frontstage {
			sb.WriteString(fmt.Sprintf("- [%s] %s: %s\n", bo.Kind, bo.Topic, bo.Script))
		}
	}
	sb.WriteString("\nSELF-SERVE ARTIFACTS\n")
	for _, a := range b.Artifacts {
		sb.WriteString("- " + a + "\n")
	}
	sb.WriteString("\nFAILURE WARNINGS\n")
	for _, w := range b.FailureWarnings {
		sb.WriteString("- " + w + "\n")
	}
	sb.WriteString("\nRECOVERY PLAN\n")
	for _, r := range b.RecoveryPlan {
		sb.WriteString("- " + r + "\n")
	}
	sb.WriteString("\nGUEST-FACING CARD\n")
	for _, c := range b.GuestCard {
		sb.WriteString("- " + c + "\n")
	}
	return sb.String()
}

func RenderMarkdown(b Blueprint) string {
	txt := RenderText(b)
	txt = strings.ReplaceAll(txt, b.Title+"\n"+strings.Repeat("=", len(b.Title)), "# "+b.Title)
	replacers := []string{"TOUCHPOINT BLUEPRINT", "## Touchpoint Blueprint", "BOUNDARY SCRIPTS", "## Boundary Scripts", "SELF-SERVE ARTIFACTS", "## Self-Serve Artifacts", "FAILURE WARNINGS", "## Failure Warnings", "RECOVERY PLAN", "## Recovery Plan", "GUEST-FACING CARD", "## Guest-Facing Card"}
	return strings.NewReplacer(replacers...).Replace(txt)
}

func RenderJSON(b Blueprint) ([]byte, error) { return json.MarshalIndent(b, "", "  ") }

func appendUnique(xs []string, v string) []string {
	for _, x := range xs {
		if x == v {
			return xs
		}
	}
	return append(xs, v)
}
func uniquePreserve(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		x = strings.TrimSpace(x)
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
func uniqueSorted(xs []string) []string { out := uniquePreserve(xs); sort.Strings(out); return out }
func fallback(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}
func costLow(score int) int {
	if score <= 3 {
		return 5
	}
	if score <= 5 {
		return 3
	}
	return 1
}
func costHigh(score int) int {
	if score >= 8 {
		return 5
	}
	if score >= 6 {
		return 3
	}
	return 1
}
func scriptBreakfast(p VisitProfile) string {
	if p.CookingWillingness <= 4 {
		return "We are happy you are here; mornings are self-serve from the breakfast shelf."
	}
	if len(p.FoodLimits) > 0 {
		return "Let’s label what works for you so nobody has to guess about food."
	}
	return "Breakfast is simple and flexible; help yourself to the labeled options."
}
func scriptPets(p VisitProfile) string {
	if len(p.Pets) == 0 && len(p.Allergies) == 0 {
		return "No special pet boundary needed."
	}
	if len(p.Pets) > 0 && len(p.Allergies) > 0 {
		return fmt.Sprintf("Because of %s and %s, we will keep pet rules explicit and the guest area protected.", strings.Join(p.Pets, ", "), strings.Join(p.Allergies, ", "))
	}
	if len(p.Pets) > 0 {
		return fmt.Sprintf("The %s rules are part of the house plan, not a test of friendliness.", strings.Join(p.Pets, ", "))
	}
	return "Allergy comfort matters; we will keep the guest area clear and predictable."
}
func scriptWork(p VisitProfile) string {
	if len(p.WorkWindows) == 0 {
		return "No protected work window."
	}
	return "I have a protected work window (" + strings.Join(p.WorkWindows, "; ") + "); you are welcome to use the self-serve options then."
}
