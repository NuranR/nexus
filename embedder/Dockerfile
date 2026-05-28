FROM ghcr.io/astral-sh/uv:python3.11-bookworm-slim

WORKDIR /app

ENV HF_HOME=/app/.cache/huggingface

COPY requirements.txt .
RUN uv pip install --system --no-cache -r requirements.txt

# Pre-download the model during the build phase to prevent runtime downloads
RUN python -c "from sentence_transformers import SentenceTransformer; SentenceTransformer('BAAI/bge-small-en-v1.5')"

COPY main.py .

EXPOSE 8000

CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
