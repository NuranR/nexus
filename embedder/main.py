from fastapi import FastAPI
from pydantic import BaseModel
from sentence_transformers import SentenceTransformer

app = FastAPI()
model = SentenceTransformer("BAAI/bge-small-en-v1.5")


class EmbedRequest(BaseModel):
    prompt: str


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/api/embeddings")
def embed(req: EmbedRequest):
    vector = model.encode(req.prompt).tolist()
    return {"embedding": vector}
