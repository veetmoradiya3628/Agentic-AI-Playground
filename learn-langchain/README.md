# Learn LangChain

Hands-on notebooks for LangChain concepts and integrations. Use Python 3.12+ and [uv](https://docs.astral.sh/uv/).

## Notebooks

| Notebook | What it covers |
| --- | --- |
| [`langchain-intro.ipynb`](./src/langchain-intro.ipynb) | Core LangChain concepts and a first model interaction. |
| [`messages.ipynb`](./src/messages.ipynb) | Message roles and conversation structures. |
| [`model-integration.ipynb`](./src/model-integration.ipynb) | Connecting chat models and provider integrations. |
| [`tools.ipynb`](./src/tools.ipynb) | Defining tools and letting models call them. |
| [`structured-output.ipynb`](./src/structured-output.ipynb) | Constraining model responses to schemas. |
| [`middleware.ipynb`](./src/middleware.ipynb) | Middleware hooks for agent behavior and control flow. |
| [`guardrails.ipynb`](./src/guardrails.ipynb) | Input, tool, and output checks around model calls. |
| [`llm_gateway.ipynb`](./src/llm_gateway.ipynb) | Provider routing, fallback, and gateway responsibilities. |

## Setup

From this directory, run `uv sync`. In VS Code, select the `learn-langchain` Python environment for notebooks in `src/`.

Guardrails and gateway examples run locally without API credentials. Other notebooks may call hosted model providers; configure credentials in a local `.env` file as described in the notebook and do not commit secrets.
