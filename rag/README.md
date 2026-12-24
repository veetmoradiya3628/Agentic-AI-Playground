# RAG

Notebooks and supporting code for document loading, retrieval-augmented generation, vector stores, and vectorless document search. Use Python 3.12+ and [uv](https://docs.astral.sh/uv/).

## Learning path

1. [`notebook/document.ipynb`](./notebook/document.ipynb) introduces document objects and metadata.
2. [`notebook/pdf_loader.ipynb`](./notebook/pdf_loader.ipynb) explores PDF ingestion.
3. [`page_index_vectorless.ipynb`](./page_index_vectorless.ipynb) demonstrates a page-index approach for long, structured documents.
4. [`notebook/rag_evaluation.ipynb`](./notebook/rag_evaluation.ipynb) covers retrieval metrics, answer review, and evaluation design.

Reusable loading, embedding, search, and vector-store code is under [`src/`](./src/). Example documents and locally built indexes are under [`data/`](./data/).

## Setup

From this directory, run `uv sync`, then select the `rag` Python environment for its notebooks in VS Code. Evaluation examples run without API credentials. Model-backed retrieval or generation examples may need provider credentials in a local `.env` file; never commit secrets.
