import os
import sys
from langchain_core.messages import HumanMessage
from tool_registry import load_tools_from_api
from agent import create_agent

TOOLS_SERVER_URL = os.getenv("TOOLS_SERVER_URL", "http://localhost:9090")


def main():
    print(f"連接 tools server：{TOOLS_SERVER_URL}")
    try:
        tools = load_tools_from_api(TOOLS_SERVER_URL)
    except Exception as e:
        print(f"無法載入 tools：{e}")
        print("請確認 go-tools-server 已啟動於 :8080")
        sys.exit(1)

    print(f"已載入 {len(tools)} 個 tools：{[t.name for t in tools]}\n")

    agent = create_agent(tools)

    print("開始對話（輸入 exit 離開）")
    print("-" * 40)

    while True:
        try:
            user_input = input("\n你：").strip()
        except (EOFError, KeyboardInterrupt):
            print("\n結束對話")
            break

        if not user_input:
            continue
        if user_input.lower() == "exit":
            break

        result = agent.invoke({"messages": [HumanMessage(content=user_input)]})
        last_message = result["messages"][-1]
        print(f"\nAgent：{last_message.content}")


if __name__ == "__main__":
    main()
