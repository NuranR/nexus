from langchain_core.messages import HumanMessage
from agent.graph import nexus_agent

def main():
    print("Initializing Nexus Agent...\n")
    
    query = "I need a dummy tool for testing my system."
    print(f"User Query: {query}")
    
    # Initialize the state
    state = {"messages": [HumanMessage(content=query)]}
    
    # Stream the graph execution
    for step in nexus_agent.stream(state, stream_mode="updates"):
        for node, values in step.items():
            print(f"\n--- Node: {node} ---")
            if "messages" in values:
                last_msg = values["messages"][-1]
                
                # Check if the model is requesting a tool call
                if hasattr(last_msg, "tool_calls") and last_msg.tool_calls:
                    print(f"Tool Call Requested: {last_msg.tool_calls[0]['name']}")
                else:
                    # return standard text
                    print(f"Output: {last_msg.content}")

if __name__ == "__main__":
    main()