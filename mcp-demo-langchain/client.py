import asyncio
import os
import sys
from pathlib import Path

from dotenv import load_dotenv
from langchain.agents import create_agent
from langchain_google_genai import ChatGoogleGenerativeAI
from langchain_mcp_adapters.client import MultiServerMCPClient


async def main():
    client = MultiServerMCPClient(
        {
            "math": {
                "command": sys.executable,
                "args": [str(Path(__file__).with_name("mathserver.py"))],
                "transport": "stdio"
            },
            "weather": {
                "url": "http://localhost:8000/mcp",
                "transport": "streamable_http",
            }
        }
    )
    
    env_file = Path(__file__).with_name(".env")
    if not env_file.is_file():
        raise FileNotFoundError("No .env file found. Add GOOGLE_API_KEY to mcp-demo-langchain/.env.")

    load_dotenv(env_file, override=True)

    google_api_key = os.getenv("GOOGLE_API_KEY")
    if not google_api_key:
        raise ValueError(f"GOOGLE_API_KEY is missing from {env_file}")

    tools = await client.get_tools()

    model = ChatGoogleGenerativeAI(
        model="gemini-3.5-flash-lite",
        google_api_key=google_api_key,
    )

    agent = create_agent(model=model, tools=tools)

    math_response = await agent.ainvoke(
        {"messages": [{"role": "user", "content": "What is (3 + 5) x 12?"}]}
    )

    print(f"Math response: {math_response['messages'][-1].text}")

    weather_response = await agent.ainvoke(
        {"messages": [{"role": "user", "content": "What is weather in surat ?"}]}
    )
    print(f"Weather response: {weather_response['messages'][-1].text}")

asyncio.run(main())