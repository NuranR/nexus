# Nexus

Nexus is a modular, pluggable tool ecosystem for AI agents. 

Instead of hardcoding tools directly into an AI agent, Nexus treats tools as independent microservices (MCP servers). When a user asks a question, the agent dynamically searches a registry to find the right tools for the job using semantic search. It then executes the chosen tools over the network. 

Think of it like an "app store" for your AI agent. You can drop in new tools at any time, and the agent will automatically discover and use them without any code changes.

## Quick Start

1. Create an `.env` file in the `agent/` directory and set the required variables like `GROQ_API_KEY`, `SCOUT_MODEL`, and `EXECUTOR_MODEL` (see `.env.example`).
2. Start the entire ecosystem (Postgres, Go Registry, Python Embedder, AI Agent, and Tool Nodes) using Docker Compose:
   ```bash
   docker compose up --build -d
   ```
3. Run a query through the agent to see it dynamically discover and use tools:
   ```bash
   docker exec -it nexus-agent-1 uv run --project agent python -m agent.main
   ```

*Currently includes two example tool nodes: a DuckDuckGo Web Search node and a Stockfish Chess Analysis node.*