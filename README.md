# Agentic AI Playground

A collection of focused Python examples and Jupyter notebooks for learning the building blocks around LLM applications: LangChain, LangGraph, retrieval-augmented generation (RAG), agents, MCP, evaluation, validation, and async programming.

This is a learning repository, not a single installable application. Most folders are independent projects with their own dependencies and virtual environments.

## Projects and learning paths

| Project | Topics and entry points |
| --- | --- |
| [`async-programming-python`](./async-programming-python/) | Python concurrency and asynchronous programming in [`main.ipynb`](./async-programming-python/main.ipynb). |
| [`data-validation`](./data-validation/) | Pydantic schemas and validated agent data in [`pydantic_for_agent.ipynb`](./data-validation/pydantic_for_agent.ipynb). |
| [`deep_agent`](./deep_agent/) | Deep agents, planning, subagents, tools, and persistent context in [`basic_deep_agent.ipynb`](./deep_agent/src/basic_deep_agent.ipynb). |
| [`learn-langchain`](./learn-langchain/) | Models, messages, tools, structured output, middleware, [guardrails](./learn-langchain/src/guardrails.ipynb), and [LLM gateways](./learn-langchain/src/llm_gateway.ipynb). Start with [`langchain-intro.ipynb`](./learn-langchain/src/langchain-intro.ipynb). |
| [`learn-langgraph`](./learn-langgraph/) | Stateful graph-based applications, a [basic chatbot](./learn-langgraph/src/basic-chatbot.ipynb), and [human-in-the-loop](./learn-langgraph/src/human-in-the-loop.ipynb) flows. |
| [`mcp-demo-langchain`](./mcp-demo-langchain/) | A LangChain client and example MCP servers/tools. |
| [`rag`](./rag/) | Document loading, chunking, vector stores, traditional and vectorless RAG, and [RAG evaluation](./rag/notebook/rag_evaluation.ipynb). Existing examples include [`document.ipynb`](./rag/notebook/document.ipynb), [`pdf_loader.ipynb`](./rag/notebook/pdf_loader.ipynb), and [`page_index_vectorless.ipynb`](./rag/page_index_vectorless.ipynb). |

## Getting started

### Requirements

- Python 3.12 or newer for the projects with a `pyproject.toml`.
- [uv](https://docs.astral.sh/uv/) for dependency and virtual-environment management.
- VS Code with the Python and Jupyter extensions to work with the notebooks.

### Set up a project

Each project with a `pyproject.toml` has its own dependency set. In a terminal, change to the project folder and sync its environment:

```powershell
cd learn-langchain
uv sync
```

Repeat from `rag`, `learn-langgraph`, `deep_agent`, or `mcp-demo-langchain` when working in those projects. This creates or updates that project's `.venv`; environments are intentionally not shared across projects.

Open a notebook in VS Code and select the Python environment for its project (for example, `learn-langchain` for notebooks under `learn-langchain/src`). The three new concept notebooks use local, deterministic examples and do not require model credentials to run.

### Configure model credentials

Some existing notebooks call hosted model or search APIs. Put required credentials in a local `.env` file in the relevant project, following that notebook's setup; never commit API keys or other secrets. Keep credentials out of notebook cells, outputs, and logs. A notebook that calls a remote service may also incur provider charges.

## Notebook guidance

- Run cells in order, especially where a later example depends on variables from earlier cells.
- Choose the environment belonging to the project that contains the notebook.
- Treat retrieved documents, user prompts, and model outputs as untrusted input.
- Evaluation scores depend on the dataset, labels, and rubric. Review examples and assumptions before using scores to compare systems.
- Some notebooks demonstrate live integrations and need credentials or external services; check the relevant project setup before running those cells.

## Repository structure

```text
async-programming-python/  Async Python examples
data-validation/           Pydantic and data validation examples
deep_agent/                Deep agent examples
learn-langchain/            LangChain concepts and integrations
learn-langgraph/            LangGraph examples
mcp-demo-langchain/         MCP client/server demo
rag/                        RAG concepts, notebooks, and supporting code/data
```
