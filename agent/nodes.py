import json
import os
from typing import Annotated, TypedDict
from dotenv import load_dotenv

from langchain_core.messages import ToolMessage, SystemMessage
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

    sys_msg = SystemMessage(
        content="You are the Nexus Scout, a routing agent. Your ONLY job is to use the 'find_relevant_tools' "
        "tool to search the registry for external systems that can solve the user's prompt. "
        "NEVER invent your own tools. NEVER try to solve the problem yourself."
    )

    messages = [sys_msg] + state["messages"]

    response = scout_with_tools.invoke(messages)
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
                ToolMessage(content=json.dumps(tools), tool_call_id=tc["id"])
            )
    return {"messages": tool_messages, "discovered_tools": discovered}


def executor_node(state: AgentState):
    """The executor dynamically binds the discovered tools and formulates a plan."""
    discovered_tools = state.get("discovered_tools", [])

    dynamic_tools = []
    for t in discovered_tools:

        def dynamic_execute(**kwargs) -> str:
            pass

        dynamic_tools.append(
            StructuredTool.from_function(
                func=dynamic_execute, name=t["name"], description=t["description"]
            )
        )

    llm = nexus_executor.bind_tools(dynamic_tools) if dynamic_tools else nexus_executor
    response = llm.invoke(state["messages"])

    return {"messages": [response]}


import requests


def execute_mcp_node(state: AgentState):
    """Bypasses the registry to execute the tool directly on the MCP server."""
    last_msg = state["messages"][-1]
    discovered_tools = state.get("discovered_tools", [])
    tool_messages = []

    for tc in last_msg.tool_calls:
        print(
            f"\n🚀 [MCP DIRECT CALL] Executor is triggering '{tc['name']}' with args: {tc['args']}"
        )

        tool_info = next((t for t in discovered_tools if t["name"] == tc["name"]), None)

        if tool_info and "endpoint" in tool_info:
            endpoint = tool_info["endpoint"]
            print(f"⚙️ Hitting {endpoint}/execute...")
            try:
                response = requests.post(
                    f"{endpoint}/execute",
                    json={"tool": tc["name"], "arguments": tc["args"]},
                    timeout=10,
                )
                response.raise_for_status()
                result = response.json().get("result", "No result found.")
                content = f"Tool output:\n{result}"
            except Exception as e:
                content = f"Execution failed: {str(e)}"
        else:
            content = f"Error: Tool '{tc['name']}' endpoint not found."

        tool_messages.append(ToolMessage(content=content, tool_call_id=tc["id"]))
    return {"messages": tool_messages}
