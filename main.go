package main

// main.go
// Trek Planner — Multi-Agent System using Google ADK Go
//
// Architecture:
//
//   User Query
//       │
//       ▼
//   ┌─────────────────────────────────────────┐
//   │         OrchestratorAgent               │
//   │  (LLM-driven routing via SubAgents)     │
//   │                                         │
//   │  "Analyze query → transfer to expert"   │
//   └─────────────┬───────────┬───────────────┘
//                 │           │           │
//        ┌────────▼──┐  ┌─────▼─────┐  ┌─▼──────────────┐
//        │  Trail    │  │  Budget   │  │  Ground        │
//        │ Researcher│  │  Planner  │  │  Reality       │
//        │           │  │           │  │                │
//        │search_    │  │estimate_  │  │get_trail_      │
//        │trails     │  │trip_cost  │  │difficulty      │
//        │           │  │           │  │                │
//        │trail_     │  │find_      │  │get_gear_       │
//        │conditions │  │deals      │  │checklist       │
//        └───────────┘  └───────────┘  │                │
//                                      │get_safety_     │
//                                      │briefing        │
//                                      └────────────────┘
//
// HOW THE ROUTING WORKS (LLM-driven delegation):
//   The Orchestrator has SubAgents. ADK automatically injects a
//   "transfer_to_agent" function call capability. The Orchestrator's LLM
//   reads the Description of each sub-agent and decides which one to call
//   based on the user's message. No manual routing code needed.
//
// EXAMPLE QUERIES TO TRY:
//   "I want to trek in California under $200. Where should I go?"
//   "What will a 2-day Point Reyes trip cost for 3 people?"
//   "I'm a beginner. Is Desolation Wilderness safe for me?"
//   "Give me a complete gear list for a Sierra Nevada summer trip"
//   "Plan a $150 weekend trek near San Francisco"
//
// RUNNING:
//   export GOOGLE_API_KEY=your_key_here
//   go run .                          # interactive CLI
//   go run . web api webui            # web UI at http://localhost:8080

import (
	"context"
	"log"
	"os"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

const (
	appName   = "california_trek_planner"
	modelName = "gemini-2.5-flash" // Best balance of speed, quality, and tool-calling
)

func main() {
	ctx := context.Background()

	// ─── 1. Initialize the Gemini model ──────────────────────────────────────
	// Uses GOOGLE_API_KEY env var (Gemini API / Google AI Studio).
	// For production: use Vertex AI service account credentials instead.
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		log.Fatal("GOOGLE_API_KEY environment variable is not set.\n" +
			"Get a free key at: https://aistudio.google.com/app/apikey\n" +
			"Then: export GOOGLE_API_KEY=your_key_here")
	}

	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		log.Fatalf("Failed to create Gemini model: %v", err)
	}

	// ─── 2. Build all function tools ─────────────────────────────────────────
	// Tools are pure Go functions wrapped with functiontool.New().
	// ADK auto-generates the JSON schema from the struct types.
	tools, err := buildTools()
	if err != nil {
		log.Fatalf("Failed to build tools: %v", err)
	}

	// ─── 3. Create the three specialist sub-agents ───────────────────────────
	// Each agent has a focused instruction + only the tools it needs.
	// The Description field is the routing signal for the orchestrator.

	researchAgent, err := newTrailResearcherAgent(model, tools)
	if err != nil {
		log.Fatalf("Failed to create research agent: %v", err)
	}

	budgetAgent, err := newBudgetPlannerAgent(model, tools)
	if err != nil {
		log.Fatalf("Failed to create budget agent: %v", err)
	}

	groundAgent, err := newGroundRealityAgent(model, tools)
	if err != nil {
		log.Fatalf("Failed to create ground reality agent: %v", err)
	}

	// ─── 4. Create the Orchestrator (root agent) ─────────────────────────────
	// This is the agent the user talks to directly.
	//
	// KEY CONCEPT: SubAgents makes ADK inject a hidden "transfer_to_agent"
	// tool into the orchestrator. When the LLM decides to delegate, it calls
	// transfer_to_agent(agent_name="trail_researcher") and ADK handles the rest.
	// You do NOT write any routing logic — the LLM reads Description fields.
	orchestrator, err := llmagent.New(llmagent.Config{
		Name:        appName,
		Description: "California trekking planner that finds trails, estimates budgets, and gives ground-reality advice for outdoor adventures.",
		Model:       model,

		// SubAgents: ADK reads Description from each to auto-route user queries.
		SubAgents: []agent.Agent{
			researchAgent,
			budgetAgent,
			groundAgent,
		},

		Instruction: `You are the California Trek Planner — a friendly, expert guide for outdoor adventures.

You have a team of three specialists you can delegate to:
- trail_researcher: Finds the best trails matching location, type, and budget
- budget_planner: Breaks down real costs and finds money-saving deals
- ground_reality: Gives honest assessment of difficulty, gear needs, and safety

HOW TO HANDLE REQUESTS:

1. For broad questions ("where should I trek in California under $200?"):
   → Delegate to trail_researcher first, then optionally budget_planner

2. For cost questions ("what will this trip cost me?"):
   → Delegate to budget_planner

3. For "am I ready?" / gear / safety questions:
   → Delegate to ground_reality

4. For comprehensive planning ("plan my full trip"):
   → First trail_researcher (find trail)
   → Then budget_planner (confirm cost fits budget)
   → Then ground_reality (gear + safety briefing)
   → Finally summarize everything in a clean "TRIP PLAN" format

5. For simple follow-up or clarification questions:
   → Answer directly yourself without delegating

ALWAYS be encouraging and specific. California has incredible trekking for every budget.
The goal is confident, well-prepared trekkers.

Start every new conversation by warmly welcoming the user and asking:
- What region of California they're interested in (or open to any)
- Their budget per person
- Number of days available
- Overnight or day hike preference`,
	})
	if err != nil {
		log.Fatalf("Failed to create orchestrator agent: %v", err)
	}

	// ─── 5. Launch ───────────────────────────────────────────────────────────
	// The launcher handles CLI, web UI, and API server modes.
	// Run modes:
	//   go run .                → interactive chat CLI
	//   go run . web api webui  → web UI at http://localhost:8080
	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(orchestrator),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Launcher failed: %v\n\nUsage:\n%s", err, l.CommandLineSyntax())
	}
}
