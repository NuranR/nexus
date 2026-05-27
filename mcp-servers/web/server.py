import json
import requests
from bs4 import BeautifulSoup
from ddgs import DDGS
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

app = FastAPI(title="Web Research MCP Server")


class ExecuteRequest(BaseModel):
    tool: str
    arguments: dict


def perform_search(query: str, max_results: int = 3) -> str:
    """Searches the web using DuckDuckGo."""
    try:
        results = DDGS().text(query, max_results=max_results)
        return json.dumps(results, indent=2)
    except Exception as e:
        return f"Search failed: {str(e)}"


def scrape_website(url: str) -> str:
    """Scrapes and extracts readable text from a URL."""
    try:
        headers = {"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"}
        response = requests.get(url, headers=headers, timeout=10)
        response.raise_for_status()

        soup = BeautifulSoup(response.text, "html.parser")

        # Remove script and style elements
        for script in soup(["script", "style"]):
            script.extract()

        # Extract text and collapse whitespace
        text = " ".join(soup.stripped_strings)

        # Truncate to roughly 8000 characters so we don't go beyond the LLM context window
        return text[:8000] + "\n...[TRUNCATED]" if len(text) > 8000 else text
    except Exception as e:
        return f"Scraping failed: {str(e)}"


@app.post("/execute")
async def execute_tool(req: ExecuteRequest):
    """The unified execution endpoint."""
    if req.tool == "web_search":
        query = req.arguments.get("query")
        if not query:
            raise HTTPException(status_code=400, detail="Query is required.")
        return {"result": perform_search(query)}

    elif req.tool == "web_scrape":
        url = req.arguments.get("url")
        if not url:
            raise HTTPException(status_code=400, detail="URL is required.")
        return {"result": scrape_website(url)}

    raise HTTPException(status_code=404, detail=f"Tool {req.tool} not found.")


@app.get("/")
async def health_check():
    """Health check endpoint for the registry to ping."""
    return {"status": "healthy"}


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=8082)
