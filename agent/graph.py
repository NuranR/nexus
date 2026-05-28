from langgraph.graph import StateGraph, START, END
from agent.nodes import (
    AgentState, 
    scout_node, 
    fetch_tools_node, 
    executor_node, 
    execute_mcp_node
)

# Edge Routing Logic
def route_after_scout(state: AgentState):
    if state["messages"][-1].tool_calls:
        return "fetch_tools"
    return "executor"

def route_after_executor(state: AgentState):
    if hasattr(state["messages"][-1], "tool_calls") and state["messages"][-1].tool_calls:
        return "execute_mcp"
    return END

# Build and Compile the Graph
builder = StateGraph(AgentState)

builder.add_node("scout", scout_node)
builder.add_node("fetch_tools", fetch_tools_node)
builder.add_node("executor", executor_node)
builder.add_node("execute_mcp", execute_mcp_node)

builder.add_edge(START, "scout")
builder.add_conditional_edges("scout", route_after_scout, {"fetch_tools": "fetch_tools", "executor": "executor"})
builder.add_edge("fetch_tools", "executor")
builder.add_conditional_edges("executor", route_after_executor, {"execute_mcp": "execute_mcp", END: END})
builder.add_edge("execute_mcp", "executor")

nexus_agent = builder.compile()