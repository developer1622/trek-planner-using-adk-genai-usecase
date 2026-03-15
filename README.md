# 🏔️ California Trek Planner — Multi-Agent System (Google ADK Go)

A demonstration of **multi-agent orchestration** using [Google ADK Go](https://github.com/google/adk-go),
built for the **Code Vipassana Season 14** kickoff at GDG Hyderabad.

This shows the exact concepts discussed in the session:
- **Multi-agent orchestration** with LLM-driven routing
- **Tool calling** with Go functions
- **Session & memory** managed by Vertex AI (ADK)
- **Sub-agent hierarchy** with specialized experts
- **Serverless-ready** architecture (runs on Cloud Run as-is)

---

## 🏗️ Architecture

```
User Query
    │
    ▼
┌─────────────────────────────────────────┐
│         OrchestratorAgent               │   ← Root agent user talks to
│   "california_trek_planner"             │
│   LLM reads sub-agent descriptions,     │
│   auto-routes via transfer_to_agent()   │
└──────────┬────────────┬─────────────────┘
           │            │            │
  ┌────────▼──┐  ┌──────▼────┐  ┌───▼────────────┐
  │  Trail    │  │  Budget   │  │  Ground        │
  │ Researcher│  │  Planner  │  │  Reality       │
  │           │  │           │  │                │
  │ 🔧 Tools: │  │ 🔧 Tools: │  │ 🔧 Tools:      │
  │ search_   │  │ estimate_ │  │ trail_         │
  │ trails    │  │ trip_cost │  │ difficulty     │
  │           │  │           │  │                │
  │ trail_    │  │ find_     │  │ gear_          │
  │ conditions│  │ deals     │  │ checklist      │
  └───────────┘  └───────────┘  │                │
                                │ safety_        │
                                │ briefing       │
                                └────────────────┘
```

### How LLM-Driven Routing Works

The Orchestrator does NOT have a switch statement. It uses ADK's AutoFlow:
1. Each sub-agent has a `Description` field — this is the routing signal.
2. ADK injects a hidden `transfer_to_agent(agent_name)` tool into the orchestrator.
3. The Orchestrator's LLM reads the query + descriptions → calls `transfer_to_agent`.
4. ADK transfers the conversation to that sub-agent.
5. Sub-agent runs its tools, generates response, returns to orchestrator.

```
// No routing code — just declare the sub-agents:
orchestrator, _ := llmagent.New(llmagent.Config{
    SubAgents: []agent.Agent{researchAgent, budgetAgent, groundAgent},
})
```

---

## 🚀 Quick Start

### Prerequisites
- Go 1.24.4+
- Gemini API key (free): https://aistudio.google.com/app/apikey

### Setup

```bash
git clone <this-repo>
cd trek-agent

# Install dependencies
go mod tidy

# Set your API key
export GOOGLE_API_KEY="your_key_here"
```

### Run (CLI mode)

```bash
go run .
```

### Run (Web UI mode) — recommended for demo

```bash
go run . web api webui
# Open: http://localhost:8080
# Select "california_trek_planner" from the dropdown
```

---

## 💬 Example Queries to Demonstrate

Copy-paste these into the chat to show the multi-agent routing in action:

**1. Full planning request (routes through all 3 agents):**
```
I want to go trekking in California this summer. My budget is $200 per person,
I have 2 days free, and I want to camp overnight. Where should I go?
```

**2. Research only:**
```
What are the best hiking trails near San Francisco under $50?
```

**3. Budget breakdown:**
```
What will a 2-day Point Reyes Coastal Loop cost for a group of 4 people?
```

**4. Ground reality check:**
```
I'm a beginner. Is Desolation Wilderness in the Sierra Nevada safe for me?
What gear do I need?
```

**5. Safety focused:**
```
Tell me everything I need to know about staying safe on a solo overnight California trek.
```

---

## 📂 Code Structure

```
trek-agent/
├── main.go          # OrchestratorAgent + ADK launcher entry point
├── agents.go        # 3 specialized sub-agents (Research, Budget, GroundReality)
├── tools.go         # 7 custom function tools (Go functions → ADK tools)
├── go.mod
├── .env.example     # Environment variables template
└── README.md
```

### Key Files Explained

**`main.go`** — The orchestrator wires everything together:
```go
orchestrator, _ := llmagent.New(llmagent.Config{
    Name:      "california_trek_planner",
    Model:     model,
    SubAgents: []agent.Agent{researchAgent, budgetAgent, groundAgent},
    Instruction: "...",
})
```

**`agents.go`** — Each sub-agent has:
- `Description`: what the orchestrator uses for routing decisions
- `Instruction`: detailed system prompt for the specialist
- `Tools`: only the tools this agent needs (tool isolation)

**`tools.go`** — Function tools follow this pattern:
```go
type SearchTrailsArgs struct {
    Region string  `json:"region" jsonschema:"California region to search"`
    Budget float64 `json:"budget" jsonschema:"Total budget in USD"`
}

func searchCaliforniaTrails(_ tool.Context, args SearchTrailsArgs) (SearchTrailsResult, error) {
    // In production: query AlloyDB with pgvector
    // For demo: curated data
}

searchTool, _ := functiontool.New(functiontool.Config{
    Name:        "search_california_trails",
    Description: "Search for trails matching region and budget",
}, searchCaliforniaTrails)
```

---

## 🔄 Production Upgrade Path

This demo uses simulated data. Here's how to make each tool production-grade:

| Tool | Demo | Production |
|------|------|------------|
| `searchCaliforniaTrails` | Hardcoded slice | AlloyDB pgvector semantic search |
| `getTrailConditions` | Hardcoded map | GCS blobs + NPS API |
| `estimateTripCost` | Formula | BigQuery historical price data |
| `findBudgetDeals` | Static list | Vertex AI + real-time partner APIs |
| `getTrailDifficulty` | Hardcoded map | AlloyDB + user review embeddings |
| `getGearChecklist` | Generic list | Vertex AI personalization by user profile |
| `getSafetyBriefing` | Static data | GCS blobs + CAL FIRE / NPS real-time alerts |

### AlloyDB Integration (replace tool data source)

```go
import "cloud.google.com/go/alloydbconn"

func searchCaliforniaTrails(toolCtx tool.Context, args SearchTrailsArgs) (SearchTrailsResult, error) {
    // Connect to AlloyDB using pgvector for semantic trail search
    db, _ := sql.Open("pgx", os.Getenv("ALLOYDB_DSN"))

    // Semantic search: embed user query → find similar trails
    embedding := getEmbedding(args.Region + " " + args.TrekType)
    rows, _ := db.Query(`
        SELECT name, location, distance, cost_usd, highlights
        FROM trails
        WHERE cost_usd <= $1
        ORDER BY trail_embedding <-> $2    -- pgvector cosine distance
        LIMIT 5
    `, args.Budget, embedding)
    // ...
}
```

### Deploy to Cloud Run

```bash
# Build container
docker build -t gcr.io/YOUR_PROJECT/trek-agent .

# Deploy serverless
gcloud run deploy trek-agent \
  --image gcr.io/YOUR_PROJECT/trek-agent \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars GOOGLE_API_KEY=$GOOGLE_API_KEY
```

---

## 🧠 Key ADK Go Concepts Demonstrated

| Concept | Where in Code |
|---------|---------------|
| `llmagent.New()` | `main.go` + `agents.go` — creates LLM-powered agents |
| `SubAgents []agent.Agent` | `main.go` — enables LLM-driven routing |
| `functiontool.New()` | `tools.go` — wraps Go functions as agent tools |
| Tool isolation | `agents.go` — each agent only gets tools it needs |
| `agent.NewSingleLoader()` | `main.go` — registers root agent with launcher |
| `full.NewLauncher()` | `main.go` — provides CLI + web UI for free |
| Struct tags for schema | `tools.go` — `json:"x" jsonschema:"description"` |

---

## 📊 Relation to Code Vipassana S14 Stack

```
This demo uses:                   Full S14 stack uses:
─────────────────                 ────────────────────
Gemini API (free)         →       Vertex AI (managed)
InMemory session          →       Vertex AI Session Service
Simulated tool data       →       AlloyDB + Spanner + BigQuery
Local process             →       Cloud Run (serverless)
Single machine            →       Google ADK multi-agent on GKE
```

---

*Built for Code Vipassana Season 14 Kickoff — GDG Hyderabad — March 2026*
