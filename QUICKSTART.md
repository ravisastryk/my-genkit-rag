# Quick Start Guide

Get your Genkit RAG system running in 5 minutes!

## Step 1: Get Your API Key

1. Go to [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Sign in with your Google account
3. Click "Create API Key"
4. Copy your API key

## Step 2: Set Up Environment

```bash
export GEMINI_API_KEY=your-api-key-here
```

Or create a `.env` file (copy from `.env.example`):
```bash
cp .env.example .env
# Edit .env and add your API key
```

## Step 3: Build the Application

```bash
go build -o genkit-rag main.go
```

## Step 4: Run It!

### Interactive Mode (Ask Multiple Questions)

```bash
./genkit-rag
```

You'll see:
```
2025/12/15 22:10:15 Indexing documents...
2025/12/15 22:10:15 Indexed: docs/flows.md (1234 bytes)
2025/12/15 22:10:15 Indexed: docs/tools.md (1567 bytes)
2025/12/15 22:10:15 Indexed: docs/rag-concepts.md (2345 bytes)
2025/12/15 22:10:15 Indexing complete. Total documents: 3

=== Genkit RAG System ===
Type your questions (or 'quit' to exit)
========================

Query:
```

Try these questions:
- "What are Genkit flows?"
- "How do I create a tool?"
- "What is RAG and how does it work?"
- "What are the benefits of using RAG?"

### Single Query Mode

```bash
./genkit-rag -query "What is RAG?"
```

### Index-Only Mode (No Queries)

```bash
./genkit-rag -index
```

## Adding Your Own Documentation

1. Create markdown files in the `docs/` directory:
```bash
echo "# My Custom Documentation" > docs/my-doc.md
echo "This is my content..." >> docs/my-doc.md
```

2. Run the application - it will automatically index your new files!

## Troubleshooting

### "GEMINI_API_KEY not set" Warning

Make sure you exported your API key:
```bash
export GEMINI_API_KEY=your-actual-key-here
```

### "No markdown files found"

Make sure you have `.md` files in the `docs/` directory:
```bash
ls docs/
```

### Build Errors

Make sure your dependencies are up to date:
```bash
go mod tidy
go build
```

## Next Steps

- Read the full [README.md](README.md) for deployment options
- Customize the system prompt in `main.go` (line 152)
- Try different Gemini models (line 150)
- Add more documentation files

## Example Session

```
$ ./genkit-rag

=== Genkit RAG System ===
Type your questions (or 'quit' to exit)
========================

Query: What are Genkit flows?

Answer: Genkit flows are strongly-typed, observable functions that serve
as the core building blocks of Genkit applications. They can be deployed
as web API endpoints and feature automatic tracing and logging for
debugging. Flows are composable and can call other flows.

Query: What is RAG?

Answer: RAG (Retrieval-Augmented Generation) is a technique that enhances
AI responses by retrieving relevant information from a knowledge base
before generating answers. It works through indexing, retrieval,
augmentation, and generation steps, providing accurate, up-to-date, and
verifiable responses without needing to fine-tune models.

Query: quit
Goodbye!
```

Enjoy building with Firebase Genkit Go!
