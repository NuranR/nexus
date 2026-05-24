import os
import requests
from langchain_core.tools import tool

REGISTRY_URL = os.environ.get(
    "REGISTRY_URL", "http://localhost:8080/v0/registries/default/tools/search"
)


@tool
def find_relevant_tools(task_description: str) -> list[dict]:
    """
    Queries the Nexus registry to find external tools capable of solving the user's task.
    Pass a natural language description of what you need to achieve.
    """
    try:
        response = requests.get(REGISTRY_URL, params={"q": task_description})
        response.raise_for_status()

        data = response.json()
        return data.get("tools") or []

    except requests.RequestException as e:
        return [{"error": f"Failed to reach registry: {str(e)}"}]
