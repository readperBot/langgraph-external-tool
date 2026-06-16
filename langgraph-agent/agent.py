from langchain_anthropic import ChatAnthropic
from langchain_core.tools import StructuredTool
from langgraph.prebuilt import create_react_agent


def create_agent(tools: list[StructuredTool]):
    llm = ChatAnthropic(model="claude-sonnet-4-6")
    return create_react_agent(llm, tools)
