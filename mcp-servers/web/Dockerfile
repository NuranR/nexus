FROM ghcr.io/astral-sh/uv:python3.11-bookworm-slim

WORKDIR /app

# Copy the server code into the container
COPY server.py .

# Install dependencies system-wide within the container using uv for speed
RUN uv pip install --system fastapi uvicorn requests beautifulsoup4 duckduckgo-search pydantic

EXPOSE 8082

CMD ["uvicorn", "server:app", "--host", "0.0.0.0", "--port", "8082"]