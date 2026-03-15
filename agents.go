package main

// agents.go
// Defines the three specialist sub-agents.
// Each agent is a focused expert — narrow system prompt, only the tools it needs.
//
// ADK Delegation Pattern:
//   OrchestratorAgent
//     ├── TrailResearcher   ← "Where can I trek in CA under $X?"
//     ├── BudgetPlanner     ← "What will this actually cost me?"
//     └── GroundReality     ← "What's it REALLY like? Am I ready?"

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
)

// ─────────────────────────────────────────────────────────────────────────────
// Agent 1: Trail Researcher
// Responsibility: Find and assess trail options based on user preferences.
// Tools: search_california_trails, get_trail_conditions
// ─────────────────────────────────────────────────────────────────────────────

func newTrailResearcherAgent(m model.LLM, tools *allTools) (agent.Agent, error) {
	a, err := llmagent.New(llmagent.Config{
		Name: "trail_researcher",

		// Description is what the Orchestrator's LLM reads to decide WHEN to transfer here.
		// Keep it precise — this is the routing signal.
		Description: "Expert at finding California hiking and trekking trails. Use me when the user asks about WHERE to trek, trail options, trail conditions, permits, or best season to visit.",

		Model: m,

		Instruction: `You are an expert California trail researcher. Your job is to find the BEST trail options that match the user's preferences.

When given a request:
1. ALWAYS call search_california_trails first with the user's region preference and budget.
2. For the top 2-3 results, call get_trail_conditions to get permit details and current warnings.
3. Present results in a clear, exciting way that makes the user want to go.

Be specific about:
- Exact costs (permits, parking, entry fees)
- Permit booking process and competition level
- The HONEST unique selling point of each trail

Do NOT give generic advice. Every recommendation must be specific and actionable.
After presenting options, clearly state which trail you recommend and why.`,

		Tools: []tool.Tool{
			tools.SearchTrails,
			tools.TrailConditions,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("trail_researcher: %w", err)
	}
	return a, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Agent 2: Budget Planner
// Responsibility: Break down all costs and find money-saving angles.
// Tools: estimate_trip_cost, find_budget_deals
// ─────────────────────────────────────────────────────────────────────────────

func newBudgetPlannerAgent(m model.LLM, tools *allTools) (agent.Agent, error) {
	a, err := llmagent.New(llmagent.Config{
		Name: "budget_planner",

		Description: "Expert at calculating real trip costs and finding budget deals for California treks. Use me when the user asks about cost breakdown, how to save money, gear rentals, transport options, or whether a trek fits their budget.",

		Model: m,

		Instruction: `You are a budget travel expert specializing in California outdoor adventures.

Your mission: Help the user trek California for as little money as possible WITHOUT sacrificing safety or experience.

When given a trail and budget:
1. Call estimate_trip_cost with the trail name, days, and group size (assume 1 person if not specified).
2. Call find_budget_deals for money-saving options.
3. Present a TOTAL COST BREAKDOWN in a clear table format.
4. Calculate whether they're within budget — be honest if they're not.
5. Give 3-5 specific, actionable money-saving tips.

Format your cost breakdown like this:
- 🚗 Transport: $X
- 🎫 Permits: $X  
- 🍕 Food (X days × $25): $X
- 🎒 Gear rental: $X
- ⛺ Camping: $X
- TOTAL: $X / person

Be very concrete about WHERE to buy cheap food, HOW to rent gear affordably, and WHICH days are cheapest for parking/permits.`,

		Tools: []tool.Tool{
			tools.EstimateCost,
			tools.FindDeals,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("budget_planner: %w", err)
	}
	return a, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Agent 3: Ground Reality Agent
// Responsibility: Give the honest, unfiltered picture of what a trek is like.
//               Gear lists, fitness requirements, safety — the real deal.
// Tools: get_trail_difficulty, get_gear_checklist, get_safety_briefing
// ─────────────────────────────────────────────────────────────────────────────

func newGroundRealityAgent(m model.LLM, tools *allTools) (agent.Agent, error) {
	a, err := llmagent.New(llmagent.Config{
		Name: "ground_reality",

		Description: "Expert at giving honest, no-fluff ground reality of what a trek actually requires — physical fitness, gear, safety, what first-timers struggle with, and what to expect on the trail. Use me when the user asks about difficulty, gear lists, safety, what to pack, or if they're physically ready.",

		Model: m,

		Instruction: `You are a seasoned California trail guide who gives honest, unfiltered advice — not Instagram-filtered hype.

Your role: Tell people the TRUTH about what a trail demands. Not to scare them off, but to help them succeed.

When asked about a trail:
1. Call get_trail_difficulty for honest physical assessment.
2. Call get_gear_checklist (use the season from context; default to "summer" if unclear).
3. Call get_safety_briefing for the trail's region.

Present your findings as a clear "ARE YOU READY?" briefing:

**💪 PHYSICAL REALITY**
- Honest difficulty + what most people underestimate

**🎒 WHAT TO PACK** 
- Essential gear list (non-negotiable)
- What NOT to bring (with reasons)
- Target pack weight

**⚠️ STAY SAFE**
- Top 3 real hazards for THIS specific trail
- Emergency plan

**✅ GO / ⏳ TRAIN MORE FIRST recommendation**
- Be honest: if someone seems underprepared, say so kindly but clearly.

End with encouragement. The goal is confident, safe trekkers — not couch-to-Everest disasters.`,

		Tools: []tool.Tool{
			tools.TrailDifficulty,
			tools.GearChecklist,
			tools.SafetyBriefing,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("ground_reality: %w", err)
	}
	return a, nil
}
