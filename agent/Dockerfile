FROM ghcr.io/astral-sh/uv:python3.11-bookworm-slim

WORKDIR /app/agent

# Copy dependency definition files
COPY pyproject.toml uv.lock ./

# Install dependencies into the local .venv
RUN uv sync --frozen

# Copy the rest of the agent code
COPY . .

WORKDIR /app

ENV PYTHONPATH=/app

# Keep the container running infinitely so we can `docker exec` into it
CMD ["tail", "-f", "/dev/null"]
