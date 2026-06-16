from typing import Any, Optional
from pydantic import BaseModel, Field, create_model
from langchain_core.tools import StructuredTool
import requests


_TYPE_MAP: dict[str, type] = {
    "string": str,
    "integer": int,
    "number": float,
    "boolean": bool,
}


def _schema_to_pydantic(schema: dict, model_name: str) -> type[BaseModel]:
    """從 JSON Schema 動態建立 Pydantic model，供 LLM 理解參數格式。"""
    properties: dict = schema.get("properties", {})
    required: list = schema.get("required", [])

    fields: dict[str, Any] = {}
    for field_name, field_schema in properties.items():
        python_type = _TYPE_MAP.get(field_schema.get("type", "string"), str)
        description = field_schema.get("description", "")
        if field_name in required:
            fields[field_name] = (python_type, Field(description=description))
        else:
            fields[field_name] = (Optional[python_type], Field(default=None, description=description))

    return create_model(model_name, **fields)


def _make_executor(tool_name: str, base_url: str):
    """建立 tool 執行 closure，呼叫外部服務的 execute endpoint。"""
    def execute(**kwargs: Any) -> str:
        try:
            resp = requests.post(
                f"{base_url}/tools/{tool_name}/execute",
                json={"parameters": kwargs},
                timeout=30,
            )
            resp.raise_for_status()
            data = resp.json()
            if data.get("error"):
                return f"執行錯誤：{data['error']}"
            return data["result"]
        except requests.RequestException as e:
            return f"API 呼叫失敗：{e}"

    execute.__name__ = tool_name
    return execute


def load_tools_from_api(base_url: str) -> list[StructuredTool]:
    """從外部服務載入所有 tool 定義，動態建立 LangChain StructuredTool。"""
    resp = requests.get(f"{base_url}/tools", timeout=10)
    resp.raise_for_status()
    tool_defs: list[dict] = resp.json()

    tools = []
    for tool_def in tool_defs:
        name = tool_def["name"]
        description = tool_def["description"]
        parameters = tool_def.get("parameters", {})

        input_model = _schema_to_pydantic(parameters, f"{name}_input")
        executor = _make_executor(name, base_url)

        tool = StructuredTool.from_function(
            func=executor,
            name=name,
            description=description,
            args_schema=input_model,
        )
        tools.append(tool)

    return tools
