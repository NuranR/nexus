FROM ghcr.io/astral-sh/uv:python3.11-bookworm-slim

# Install the stockfish engine
RUN apt-get update && apt-get install -y stockfish && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy pyproject.toml and lockfile
COPY pyproject.toml uv.lock ./

# Install dependencies using uv sync (this creates the .venv and installs everything fast)
RUN uv sync --frozen

# Copy the rest of the application
COPY . .

EXPOSE 8081

# Run the application using uv run to ensure it runs inside the managed environment
CMD ["uv", "run", "uvicorn", "server:app", "--host", "0.0.0.0", "--port", "8081"]
