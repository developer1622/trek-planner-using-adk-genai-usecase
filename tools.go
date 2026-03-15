package main

// tools.go
// All custom function tools used by the trek planning sub-agents.
// Real tools would call external APIs (AlloyDB, GCS, external trail APIs).
// For the demo, we simulate realistic California trekking data.

import (
	"fmt"
	"strings"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Trail Research Tools  (used by ResearchAgent)
// ─────────────────────────────────────────────────────────────────────────────

// SearchTrailsArgs defines the input for the trail search tool.
type SearchTrailsArgs struct {
	Region   string  `json:"region" jsonschema:"California region, e.g. 'Northern California', 'Sierra Nevada', 'Bay Area', 'Southern California'"`
	TrekType string  `json:"trek_type" jsonschema:"Type of trek: 'day-hike', 'overnight', or 'backpacking'"`
	Budget   float64 `json:"budget" jsonschema:"Total budget per person in USD"`
}

// TrailSummary is a single trail recommendation.
type TrailSummary struct {
	Name       string  `json:"name"`
	Location   string  `json:"location"`
	Distance   string  `json:"distance"`
	Duration   string  `json:"duration"`
	CostUSD    float64 `json:"estimated_cost_usd"`
	Highlights string  `json:"highlights"`
}

// SearchTrailsResult is the tool response.
type SearchTrailsResult struct {
	Status string         `json:"status"`
	Trails []TrailSummary `json:"trails"`
	Note   string         `json:"note"`
}

// searchCaliforniaTrails finds trekking options within budget.
// In production: query AlloyDB with pgvector for semantic trail search.
func searchCaliforniaTrails(_ tool.Context, args SearchTrailsArgs) (SearchTrailsResult, error) {
	// Simulated trail database — in production this is an AlloyDB pgvector query
	allTrails := []TrailSummary{
		{
			Name:       "Point Reyes Coastal Loop",
			Location:   "Point Reyes National Seashore, Marin County, Northern California",
			Distance:   "25 miles",
			Duration:   "2 days / 1 night",
			CostUSD:    45.0,
			Highlights: "Pacific coastline, elephant seals, lighthouses. Free camping at Coast Camp. Zero crowds on weekdays.",
		},
		{
			Name:       "Mount Tamalpais via Steep Ravine Trail",
			Location:   "Marin County, Bay Area",
			Distance:   "12 miles round-trip",
			Duration:   "1 day",
			CostUSD:    5.0,
			Highlights: "Old-growth redwood forests, panoramic bay views, waterfall. Best sunrise hike in the Bay Area.",
		},
		{
			Name:       "Desolation Wilderness – Lake Aloha",
			Location:   "El Dorado County, Sierra Nevada",
			Distance:   "18 miles round-trip",
			Duration:   "2 days / 1 night",
			CostUSD:    15.0,
			Highlights: "Granite alpine lakes, swimming holes, crystal-clear water. Permit only $10/person. Feels like Patagonia.",
		},
		{
			Name:       "Henry W. Coe State Park Backpack",
			Location:   "Santa Clara County, Bay Area Hills",
			Distance:   "25 miles",
			Duration:   "2 days / 1 night",
			CostUSD:    18.0,
			Highlights: "California's largest state park. Untouched golden hills, spring wildflowers, almost no tourists.",
		},
		{
			Name:       "San Jacinto Peak via Palm Springs Aerial Tramway",
			Location:   "Palm Springs, Southern California",
			Distance:   "11 miles round-trip",
			Duration:   "1 day",
			CostUSD:    35.0,
			Highlights: "Ride tram from desert floor (100°F) to 10,834ft alpine summit. Snow year-round possible. Insane views.",
		},
		{
			Name:       "Lost Coast Trail – Northern Section",
			Location:   "Humboldt / Mendocino County, Northern California",
			Distance:   "24 miles one-way",
			Duration:   "3 days / 2 nights",
			CostUSD:    60.0,
			Highlights: "No roads. No crowds. Black sand beaches, tide pools, Roosevelt elk. California's most remote trail.",
		},
		{
			Name:       "Yosemite: Clouds Rest Summit",
			Location:   "Yosemite National Park, Sierra Nevada",
			Distance:   "14 miles round-trip",
			Duration:   "1 day",
			CostUSD:    35.0,
			Highlights: "Better views than Half Dome with 10% of the crowds. $35 park entry = total cost. Sunrise slot recommended.",
		},
	}

	var results []TrailSummary
	for _, t := range allTrails {
		if t.CostUSD <= args.Budget {
			results = append(results, t)
		}
	}
	if len(results) == 0 {
		return SearchTrailsResult{Status: "no_results", Note: "No trails found in budget"}, nil
	}
	return SearchTrailsResult{
		Status: "success",
		Trails: results,
		Note:   fmt.Sprintf("Found %d California trail options within $%.0f budget", len(results), args.Budget),
	}, nil
}

// ─── Trail Conditions Tool ────────────────────────────────────────────────────

// ConditionsArgs input for trail conditions lookup.
type ConditionsArgs struct {
	TrailName string `json:"trail_name" jsonschema:"The trail name to check conditions for"`
}

// ConditionsResult details about a trail's conditions and permits.
type ConditionsResult struct {
	Status         string `json:"status"`
	BestSeason     string `json:"best_season"`
	PermitRequired bool   `json:"permit_required"`
	PermitCost     string `json:"permit_cost"`
	HowToBook      string `json:"how_to_book_permit"`
	WaterAvail     bool   `json:"water_sources_available"`
	Warnings       string `json:"current_warnings"`
}

// getTrailConditions returns real-world conditions for a named trail.
// In production: pulls from GCS blobs containing NPS/AllTrails condition feeds.
func getTrailConditions(_ tool.Context, args ConditionsArgs) (ConditionsResult, error) {
	db := map[string]ConditionsResult{
		"point reyes coastal loop": {
			Status: "success", BestSeason: "Year-round; best March–May and Sept–Nov",
			PermitRequired: true, PermitCost: "Free",
			HowToBook:  "recreation.gov — book up to 2 months in advance; fills fast",
			WaterAvail: true, Warnings: "Check closures during tule elk calving (May–Jul in Tomales Point zone)",
		},
		"desolation wilderness – lake aloha": {
			Status: "success", BestSeason: "July–September only (snowbound otherwise)",
			PermitRequired: true, PermitCost: "$10/person/night",
			HowToBook:  "recreation.gov — VERY competitive, apply 6 months ahead for weekends",
			WaterAvail: true, Warnings: "Bear canister REQUIRED by law. Afternoon thunderstorms common July–Aug. Bring sunscreen.",
		},
		"mount tamalpais via steep ravine trail": {
			Status: "success", BestSeason: "Year-round; avoid summer fog by starting before 8am",
			PermitRequired: false, PermitCost: "Free",
			HowToBook:  "No permit needed. Day-use parking fee $8 at trailhead.",
			WaterAvail: false, Warnings: "No water on trail. Parking fills by 9am on weekends. Arrive early.",
		},
		"san jacinto peak via palm springs aerial tramway": {
			Status: "success", BestSeason: "May–October for summit; year-round via tram",
			PermitRequired: false, PermitCost: "Tram ticket $35 covers wilderness permit",
			HowToBook:  "Buy tram tickets at pstramway.com; no advance trail permit needed",
			WaterAvail: true, Warnings: "Weather changes fast at summit. Snow gear May be needed. Start tram by 10am.",
		},
	}

	key := strings.ToLower(args.TrailName)
	if r, ok := db[key]; ok {
		return r, nil
	}
	// Generic fallback
	return ConditionsResult{
		Status: "success", BestSeason: "Spring (Mar–May) and Fall (Sept–Nov) generally best",
		PermitRequired: false, PermitCost: "Check recreation.gov",
		HowToBook:  "See California State Parks or National Park Service website",
		WaterAvail: true, Warnings: "Always check trail conditions 48hrs before departure",
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Budget Planner Tools  (used by BudgetAgent)
// ─────────────────────────────────────────────────────────────────────────────

// CostArgs input for trip cost estimation.
type CostArgs struct {
	TrailName string `json:"trail_name" jsonschema:"Name of the trail"`
	NumDays   int    `json:"num_days" jsonschema:"Number of days for the trip"`
	GroupSize int    `json:"group_size" jsonschema:"Number of people in the group"`
}

// CostBreakdown detailed cost per person.
type CostBreakdown struct {
	Status          string  `json:"status"`
	TotalPerPerson  float64 `json:"total_cost_per_person_usd"`
	TransportCost   float64 `json:"transport_usd"`
	PermitCost      float64 `json:"permit_usd"`
	FoodCost        float64 `json:"food_usd"`
	GearRentalCost  float64 `json:"gear_rental_usd"`
	CampingCost     float64 `json:"camping_usd"`
	MoneySavingTips string  `json:"money_saving_tips"`
}

// estimateTripCost breaks down cost per person for a trek.
// In production: uses Vertex AI + BigQuery to analyze historical price data.
func estimateTripCost(_ tool.Context, args CostArgs) (CostBreakdown, error) {
	// Realistic cost estimates for California treks
	perDayFood := 25.0 // dehydrated meals + snacks from grocery store

	// Trail-specific costs
	trailCosts := map[string]struct {
		permit    float64
		transport float64
		camping   float64
		gearRent  float64
	}{
		"point reyes coastal loop":                         {permit: 0, transport: 15, camping: 0, gearRent: 0},
		"desolation wilderness – lake aloha":               {permit: 10, transport: 30, camping: 0, gearRent: 20},
		"mount tamalpais via steep ravine trail":           {permit: 0, transport: 8, camping: 0, gearRent: 0},
		"san jacinto peak via palm springs aerial tramway": {permit: 0, transport: 35, camping: 0, gearRent: 0},
		"lost coast trail – northern section":              {permit: 0, transport: 50, camping: 0, gearRent: 20},
	}

	defaults := struct {
		permit, transport, camping, gearRent float64
	}{0, 20, 0, 15}

	key := strings.ToLower(args.TrailName)
	costs, ok := trailCosts[key]
	if !ok {
		costs.permit = defaults.permit
		costs.transport = defaults.transport
		costs.camping = defaults.camping
		costs.gearRent = defaults.gearRent
	}

	// If group > 3 people, split transport cost
	transportPerPerson := costs.transport
	if args.GroupSize > 1 {
		transportPerPerson = costs.transport / float64(args.GroupSize)
	}

	foodTotal := perDayFood * float64(args.NumDays)
	total := transportPerPerson + costs.permit + foodTotal + costs.gearRent + costs.camping

	return CostBreakdown{
		Status:         "success",
		TotalPerPerson: total,
		TransportCost:  transportPerPerson,
		PermitCost:     costs.permit,
		FoodCost:       foodTotal,
		GearRentalCost: costs.gearRent,
		CampingCost:    costs.camping,
		MoneySavingTips: fmt.Sprintf(
			"1. Buy food at Trader Joe's before the trip (saves ~40%%). "+
				"2. Group of %d splits gas/transport = $%.0f/person. "+
				"3. Rent gear from REI Co-op (member discount 20%%). "+
				"4. Bring a water filter (saves buying water). "+
				"5. Apply for permit on Tuesday morning when cancellations drop.",
			args.GroupSize, transportPerPerson,
		),
	}, nil
}

// ─── Gear & Accommodation Deals Tool ─────────────────────────────────────────

// DealsArgs input for finding budget gear/stay options.
type DealsArgs struct {
	Region    string  `json:"region" jsonschema:"Region in California, e.g. 'Bay Area', 'Sierra Nevada'"`
	BudgetUSD float64 `json:"budget_usd" jsonschema:"Remaining budget in USD per person"`
}

// Deal represents a single deal or resource.
type Deal struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Cost        float64 `json:"cost_usd"`
	Description string  `json:"description"`
}

// DealsResult list of budget-friendly options.
type DealsResult struct {
	Status string `json:"status"`
	Deals  []Deal `json:"deals"`
	Tip    string `json:"pro_tip"`
}

// findBudgetDeals returns budget gear rentals, transport, and accommodation options.
// In production: queries Spanner for real-time price data from partner APIs.
func findBudgetDeals(_ tool.Context, args DealsArgs) (DealsResult, error) {
	deals := []Deal{
		{Name: "REI Gear Rental", Type: "gear", Cost: 25,
			Description: "Full backpacking kit (pack, tent, sleeping bag, pad). REI member gets 20% off."},
		{Name: "Caltrain + Bus to Trailhead", Type: "transport", Cost: 12,
			Description: "Bay Area trails: Caltrain to Mill Valley, then West Marin Stage Bus to trailhead. Way cheaper than driving."},
		{Name: "iOverlander App", Type: "camping", Cost: 0,
			Description: "Finds free dispersed camping near any California trail. No permit, no fee."},
		{Name: "Trader Joe's Freeze-Dried Meals", Type: "food", Cost: 5,
			Description: "$5/meal vs $15 at outdoor retailers. Same nutrition, fraction of cost."},
		{Name: "Mountain Hardwear Outlet – Berkeley", Type: "gear", Cost: 0,
			Description: "Discontinued gear at 50-70% off. Great for budget outfitting before a trip."},
		{Name: "HipCamp – Private Land Camping", Type: "camping", Cost: 15,
			Description: "Farm/ranch camping near trails. Often has water, fire rings. Way cheaper than established campgrounds."},
	}

	// Filter to budget
	var affordable []Deal
	for _, d := range deals {
		if d.Cost <= args.BudgetUSD/3 { // heuristic: single item shouldn't exceed 1/3 of remaining budget
			affordable = append(affordable, d)
		}
	}
	if len(affordable) == 0 {
		affordable = deals // show all if none match
	}

	return DealsResult{
		Status: "success",
		Deals:  affordable,
		Tip:    "The single biggest money-saver: go mid-week (Tues-Thur). Parking is free at many trailheads, campgrounds are half-empty, and you can often grab cancelled permits same-day.",
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: Ground Reality Tools  (used by GroundRealityAgent)
// ─────────────────────────────────────────────────────────────────────────────

// DifficultyArgs input for trail difficulty lookup.
type DifficultyArgs struct {
	TrailName string `json:"trail_name" jsonschema:"Name of the trail to assess"`
}

// DifficultyResult honest assessment of what the trail requires.
type DifficultyResult struct {
	Status           string `json:"status"`
	Rating           string `json:"difficulty_rating"`
	ElevationGain    string `json:"elevation_gain"`
	FitnessLevel     string `json:"recommended_fitness_level"`
	HoursOfTraining  string `json:"suggested_training_beforehand"`
	HonestAssessment string `json:"honest_ground_reality"`
}

// getTrailDifficulty gives an honest assessment of physical demands.
// In production: enriched with user reviews from AlloyDB vector search.
func getTrailDifficulty(_ tool.Context, args DifficultyArgs) (DifficultyResult, error) {
	db := map[string]DifficultyResult{
		"point reyes coastal loop": {
			Status: "success", Rating: "Moderate",
			ElevationGain:    "~1,200 ft total over 25 miles",
			FitnessLevel:     "Can do 5+ mile walks comfortably",
			HoursOfTraining:  "2-3 weekend hikes with a loaded pack before the trip",
			HonestAssessment: "The distance sounds scary but it's very flat. The real challenge is carrying your overnight pack (25-35 lbs). The coastal wind at Limantour Spit will drain you more than the elevation. Very doable for a first overnight hike.",
		},
		"desolation wilderness – lake aloha": {
			Status: "success", Rating: "Moderate-Strenuous",
			ElevationGain:    "~2,000 ft, mostly in first 5 miles",
			FitnessLevel:     "Regular hiker, comfortable with sustained climbing",
			HoursOfTraining:  "3-4 training hikes including one with full pack on hills",
			HonestAssessment: "The first 5 miles hit you hard at altitude (7,000+ ft start). If you live at sea level, go slow the first day. After the initial climb, it's rolling granite — magical. The lakes are worth every step. Altitude sickness is the #1 trip-ender here.",
		},
		"mount tamalpais via steep ravine trail": {
			Status: "success", Rating: "Easy-Moderate",
			ElevationGain:    "~2,400 ft over 12 miles (out-and-back)",
			FitnessLevel:     "Basic fitness, comfortable walking for 4-5 hours",
			HoursOfTraining:  "None needed if you walk regularly",
			HonestAssessment: "The name says steep and it means it near the bottom. The 'ladders' section in Webb Creek adds fun scrambling. But it's all very manageable. The descent on the Dipsea Trail side is slippery when wet. Great intro hike that punches way above its difficulty.",
		},
		"san jacinto peak via palm springs aerial tramway": {
			Status: "success", Rating: "Strenuous",
			ElevationGain:    "~2,300 ft from tram station at 8,516 ft",
			FitnessLevel:     "Fit hiker, comfortable with 5+ hour sustained effort",
			HoursOfTraining:  "Go on 2-3 strenuous hikes beforehand. Altitude acclimatization helps.",
			HonestAssessment: "Starting at 8,500 ft is the wildcard. Many people underestimate altitude at this level — you'll be huffing on flat ground. The tram makes access easy but don't be fooled: this is a real mountain. Weather changes in 20 minutes. Bring layers even on a hot desert day below.",
		},
	}

	key := strings.ToLower(args.TrailName)
	if r, ok := db[key]; ok {
		return r, nil
	}
	return DifficultyResult{
		Status: "success", Rating: "Moderate",
		ElevationGain:    "Varies — check AllTrails for exact profile",
		FitnessLevel:     "Regular hiker",
		HoursOfTraining:  "2-3 training hikes recommended",
		HonestAssessment: "Prepare for the unexpected. California trails can shift from easy to demanding quickly. Always bring more water than you think you need.",
	}, nil
}

// ─── Gear Checklist Tool ─────────────────────────────────────────────────────

// GearArgs input for gear checklist.
type GearArgs struct {
	TrailName string `json:"trail_name" jsonschema:"Trail name"`
	Season    string `json:"season" jsonschema:"Season: 'spring', 'summer', 'fall', or 'winter'"`
	TrekDays  int    `json:"trek_days" jsonschema:"Number of days for the trek"`
}

// GearResult gear checklist and what NOT to bring.
type GearResult struct {
	Status       string   `json:"status"`
	Essential    []string `json:"essential_gear"`
	Optional     []string `json:"nice_to_have"`
	DoNotBring   []string `json:"leave_at_home"`
	WeightTarget string   `json:"target_pack_weight"`
}

// getGearChecklist returns a practical, no-fluff gear list.
// In production: personalized using session memory + user fitness profile from Vertex AI.
func getGearChecklist(_ tool.Context, args GearArgs) (GearResult, error) {
	essential := []string{
		"10-liter water capacity + Sawyer Squeeze filter",
		"Bear canister (required in Sierra Nevada, highly recommended everywhere)",
		"Headlamp with extra batteries",
		"First aid kit (blister care is #1 priority)",
		"Emergency space blanket",
		"Map + compass (offline AllTrails download on phone)",
		"Trekking poles (saves 25% energy on descents)",
		"Sun protection: SPF 50 sunscreen, sunglasses, hat",
		"Layers: moisture-wicking base, insulating mid, rain shell",
		"Broken-in trail shoes/boots (NOT new on a trip)",
	}

	if args.TrekDays > 1 {
		essential = append(essential,
			"Ultralight tent OR bivy + tarp",
			"Sleeping bag rated 15°F below expected low",
			"Sleeping pad (R-value 3+ for Sierra, 2 for coast)",
			"Backpacking stove + fuel + pot",
			"Hang bag or bear canister for food storage",
		)
	}

	if args.Season == "winter" || args.Season == "spring" {
		essential = append(essential, "Microspikes or crampons", "Waterproof gaiters")
	}

	return GearResult{
		Status:    "success",
		Essential: essential,
		Optional:  []string{"Solar charger for phone", "Trekking poles (if not already listed)", "Camera/GoPro", "Packable camp chair (0.5 lb)"},
		DoNotBring: []string{
			"Cotton clothing (stays wet, causes hypothermia)",
			"Heavy camp shoes (just use camp socks)",
			"Full-size toiletries (get travel sizes)",
			"More than 2 changes of clothes for any length trip",
			"Paper maps as your only navigation",
		},
		WeightTarget: fmt.Sprintf("Target: under 25 lbs for %d day trip. Every ounce is felt over miles.", args.TrekDays),
	}, nil
}

// ─── Safety Tips Tool ────────────────────────────────────────────────────────

// SafetyArgs input for safety briefing.
type SafetyArgs struct {
	TrailName string `json:"trail_name" jsonschema:"Trail name for specific safety context"`
	Region    string `json:"region" jsonschema:"California region for regional hazards"`
}

// SafetyResult practical safety information.
type SafetyResult struct {
	Status          string   `json:"status"`
	WildlifeHazards []string `json:"wildlife_hazards"`
	WeatherHazards  []string `json:"weather_hazards"`
	EmergencyInfo   string   `json:"emergency_contacts"`
	RulesReminder   []string `json:"leave_no_trace_rules"`
	ProTip          string   `json:"local_pro_tip"`
}

// getSafetyBriefing returns practical safety info.
func getSafetyBriefing(_ tool.Context, args SafetyArgs) (SafetyResult, error) {
	return SafetyResult{
		Status: "success",
		WildlifeHazards: []string{
			"Black bears: hang food 200ft from camp minimum, use bear canister in Sierra",
			"Mountain lions: rare but present — make noise, travel in groups, never run",
			"Rattlesnakes: watch where you step, especially on warm rocks in spring/fall",
			"Ticks: check entire body after hiking through brush — Lyme disease is real in NorCal",
		},
		WeatherHazards: []string{
			"Sierra Nevada: afternoon thunderstorms July–Aug. Off summits by noon.",
			"Coast: fog rolls in fast, temperatures can drop 25°F in 30 minutes",
			"Desert (SoCal): heat exhaustion risk above 90°F. Hike by 6am, be done by noon.",
			"Any mountain: check weather on mountain-forecast.com, not just phone weather",
		},
		EmergencyInfo: "911 works in most CA regions. Garmin inReach Mini ($350, $15/mo plan) = satellite SOS anywhere. Leave a detailed trip plan with a trusted contact: exact trail, campsites, return time. Ranger emergency lines: NPS 415-464-5100 (Point Reyes), 530-543-2694 (Desolation).",
		RulesReminder: []string{
			"Pack out everything including food scraps and orange peels",
			"Camp 200ft from water sources, trails, and other campers",
			"Bury human waste 6-8 inches deep, 200ft from water",
			"No campfires above treeline or during fire bans (most of CA summer)",
			"Do NOT pick plants or disturb wildlife",
		},
		ProTip: "Download the Gaia GPS app before you go. It has offline topo maps for every California trail. Free version is good enough. It's saved many lives.",
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// buildTools — constructs all tool.Tool instances from the functions above.
// Call this once and distribute tools to the right agents.
// ─────────────────────────────────────────────────────────────────────────────

type allTools struct {
	// Research Agent tools
	SearchTrails    tool.Tool
	TrailConditions tool.Tool
	// Budget Agent tools
	EstimateCost tool.Tool
	FindDeals    tool.Tool
	// Ground Reality Agent tools
	TrailDifficulty tool.Tool
	GearChecklist   tool.Tool
	SafetyBriefing  tool.Tool
}

func buildTools() (*allTools, error) {
	searchTrailsTool, err := functiontool.New(
		functiontool.Config{
			Name:        "search_california_trails",
			Description: "Search for trekking and hiking trails in California filtered by region, type, and budget. Returns a list of matching trails with cost estimates.",
		},
		searchCaliforniaTrails,
	)
	if err != nil {
		return nil, fmt.Errorf("searchTrails: %w", err)
	}

	conditionsTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_trail_conditions",
			Description: "Get current conditions for a specific trail including permits, best season, water availability, and active warnings.",
		},
		getTrailConditions,
	)
	if err != nil {
		return nil, fmt.Errorf("trailConditions: %w", err)
	}

	costTool, err := functiontool.New(
		functiontool.Config{
			Name:        "estimate_trip_cost",
			Description: "Calculate a detailed cost breakdown per person for a given trail, number of days, and group size. Includes transport, permits, food, gear rental, and camping.",
		},
		estimateTripCost,
	)
	if err != nil {
		return nil, fmt.Errorf("estimateCost: %w", err)
	}

	dealsTool, err := functiontool.New(
		functiontool.Config{
			Name:        "find_budget_deals",
			Description: "Find budget-friendly deals on gear rental, transport, food, and accommodation for California trekking within a given budget.",
		},
		findBudgetDeals,
	)
	if err != nil {
		return nil, fmt.Errorf("findDeals: %w", err)
	}

	difficultyTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_trail_difficulty",
			Description: "Get an honest, ground-reality assessment of a trail's physical demands including elevation, fitness requirements, and what first-timers typically struggle with.",
		},
		getTrailDifficulty,
	)
	if err != nil {
		return nil, fmt.Errorf("trailDifficulty: %w", err)
	}

	gearTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_gear_checklist",
			Description: "Get a practical gear checklist for a specific trail and season, including what to bring, what is optional, and what NOT to bring.",
		},
		getGearChecklist,
	)
	if err != nil {
		return nil, fmt.Errorf("gearChecklist: %w", err)
	}

	safetyTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_safety_briefing",
			Description: "Get safety information for a trail including wildlife hazards, weather risks, emergency contacts, and Leave No Trace rules.",
		},
		getSafetyBriefing,
	)
	if err != nil {
		return nil, fmt.Errorf("safetyBriefing: %w", err)
	}

	return &allTools{
		SearchTrails:    searchTrailsTool,
		TrailConditions: conditionsTool,
		EstimateCost:    costTool,
		FindDeals:       dealsTool,
		TrailDifficulty: difficultyTool,
		GearChecklist:   gearTool,
		SafetyBriefing:  safetyTool,
	}, nil
}
