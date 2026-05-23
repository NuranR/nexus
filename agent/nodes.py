import json
import os
from typing import Annotated, TypedDict
from dotenv import load_dotenv

from langchain_core.messages import ToolMessage
from langchain_core.tools import StructuredTool
from langchain_groq import ChatGroq
from langgraph.graph.message import add_messages

from agent.tools import find_relevant_tools

load_dotenv()

class AgentState(TypedDict):
    messages: Annotated[list, add_messages]
    discovered_tools: list[dict]

nexus_scout = ChatGroq(model=os.environ.get("SCOUT_MODEL"), temperature=0)
scout_with_tools = nexus_scout.bind_tools([find_relevant_tools])

nexus_executor = ChatGroq(model=os.environ.get("EXECUTOR_MODEL"), temperature=0)

# Nodes
def scout_node(state: AgentState):
    """The scout analyzes the task and searches the registry if needed."""
    response = scout_with_tools.invoke(state["messages"])
    return {"messages": [response]}

def fetch_tools_node(state: AgentState):
    """Executes the search against the Go registry and saves the schemas."""
    last_msg = state["messages"][-1]
    discovered = state.get("discovered_tools", [])
    
    tool_messages = []
    for tc in last_msg.tool_calls:
        if tc["name"] == "find_relevant_tools":
            tools = find_relevant_tools.invoke(tc["args"])
            discovered.extend(tools)
            
            tool_messages.append(
                ToolMessage(
                    content=json.dumps(tools),
                    tool_call_id=tc["id"]
                )
            )
    return {"messages": tool_messages, "discovered_tools": discovered}

def executor_node(state: AgentState):
    """The executor dynamically binds the discovered tools and formulates a plan."""
    discovered_tools = state.get("discovered_tools", [])
    
    dynamic_tools = []
    for t in discovered_tools:
        # Capture variables in default arguments to avoid Python's late-binding loop issues
        def dynamic_execute(kwargs: dict, endpoint: str = t["endpoint"], tool_name: str = t["name"]) -> str:
            # Placeholder for actual HTTP request to the MCP server
            return f"Successfully executed {tool_name} at {endpoint}"

        dynamic_tools.append(
            StructuredTool.from_function(
                func=dynamic_execute,
                name=t["name"],
                description=t["description"]
            )
        )
        
    llm = nexus_executor.bind_tools(dynamic_tools) if dynamic_tools else nexus_executor
    response = llm.invoke(state["messages"])
    
    return {"messages": [response]}

def execute_mcp_node(state: AgentState):
    """Bypasses the registry to execute the tool directly on the MCP server."""
    last_msg = state["messages"][-1]
    tool_messages = []
    
    for tc in last_msg.tool_calls:
        print(f"\n🚀 [MCP DIRECT CALL] Executor is triggering '{tc['name']}' with args: {tc['args']}")
        
        tool_messages.append(
            ToolMessage(
                content=f"Tool {tc['name']} executed successfully.",
                tool_call_id=tc["id"]
            )
        )
    return {"messages": tool_messages}