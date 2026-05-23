import os
from dotenv import load_dotenv
from langchain_groq import ChatGroq
from agent.tools import find_relevant_tools

load_dotenv()

llm = ChatGroq(
    model="llama3-70b-8192",
    temperature=0,
    api_key=os.getenv("GROQ_API_KEY")
)

# Bind the meta-tool to the LLM
router_agent = llm.bind_tools([find_relevant_tools])

def route_query(user_query: str):
    """Passes the user query to the router to discover required tools."""
    print(f"Routing query: '{user_query}'...")
    response = router_agent.invoke(user_query)
    
    return response.tool_calls