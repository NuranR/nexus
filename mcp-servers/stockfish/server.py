import chess
import chess.engine
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

app = FastAPI(title="Stockfish MCP Server")

# Ubuntu default path. Adjust if `which stockfish` gives a different path.
STOCKFISH_PATH = "/usr/games/stockfish"


class ExecuteRequest(BaseModel):
    tool: str
    arguments: dict


async def analyze_position(fen: str, depth: int = 15) -> str:
    """Core logic to communicate with the Stockfish binary via UCI."""
    try:
        board = chess.Board(fen)
    except ValueError:
        return "Error: Invalid FEN string."

    try:
        # Open asynchronous connection to the Stockfish C++ binary
        _, engine = await chess.engine.popen_uci(STOCKFISH_PATH)
        limit = chess.engine.Limit(depth=depth)

        info = await engine.analyse(board, limit)
        best_move = info.get("pv")[0] if info.get("pv") else None
        score = info.get("score")

        await engine.quit()

        if not best_move:
            return "No valid moves found (Checkmate/Stalemate)."

        eval_str = str(score.white()) if score else "Unknown"
        return f"Best move: {best_move}\nEvaluation (White): {eval_str}\nDepth: {depth}"

    except Exception as e:
        return f"Stockfish Engine error: {str(e)}"


@app.post("/execute")
async def execute_tool(req: ExecuteRequest):
    """The endpoint your LangGraph agent will hit."""
    if req.tool == "analyze_position":
        fen = req.arguments.get("fen")
        depth = req.arguments.get("depth", 15)

        if not fen:
            raise HTTPException(status_code=400, detail="FEN string is required.")

        result = await analyze_position(fen, depth)
        return {"result": result}

    raise HTTPException(status_code=404, detail=f"Tool {req.tool} not found.")


@app.get("/")
async def health_check():
    """Health check endpoint for the registry to ping."""
    return {"status": "healthy"}


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=8081)
