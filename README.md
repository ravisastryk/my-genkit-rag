# Genkit RAG System

A production-ready Retrieval-Augmented Generation (RAG) system built with Firebase Genkit for Go. This application demonstrates how to build an AI-powered documentation query system using vector embeddings and Google's Gemini AI.

## Overview

This project showcases a complete RAG implementation that:
- Indexes markdown documentation files into a local vector database
- Retrieves relevant context based on user queries
- Generates accurate answers using Google's Gemini AI model
- Provides both interactive and single-query modes

## What is Genkit?

Firebase Genkit is Google's open-source framework for building production-ready AI applications. It provides:

- **Type-safe Flows**: Observable, deployable functions with automatic tracing
- **Plugin Architecture**: Extensible system for AI models, vector stores, and tools
- **Built-in Observability**: Automatic logging, tracing, and debugging
- **Production Ready**: Designed for real-world applications with error handling and retry logic
- **Multi-language Support**: Available for JavaScript, Go, and Python

## Features

- **Local Vector Storage**: Uses localvec plugin for development and testing
- **Google Gemini Integration**: Powered by Gemini 2.0 Flash for fast, accurate responses
- **Interactive CLI**: Ask questions in a conversational interface
- **Single Query Mode**: Run one-off queries via command-line arguments
- **Document Indexing**: Automatically processes and indexes markdown files
- **Context-Aware Answers**: Retrieves relevant documentation before generating responses

## Prerequisites

- Go 1.24 or later
- Google Gemini API key (get one from [Google AI Studio](https://makersuite.google.com/app/apikey))

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd my-genkit-rag
```

2. Install dependencies:
```bash
go mod tidy
```

3. Set up your Gemini API key:
```bash
export GEMINI_API_KEY=your-api-key-here
```

## Project Structure

```
my-genkit-rag/
├── main.go              # Main application with RAG implementation
├── go.mod               # Go module definition
├── docs/                # Documentation files to be indexed
│   ├── flows.md         # Genkit flows documentation
│   ├── tools.md         # Genkit tools documentation
│   └── rag-concepts.md  # RAG concepts and best practices
└── rag_store/           # Local vector database (created automatically)
```

## Usage

### Interactive Mode

Run the application without arguments to enter interactive mode:

```bash
go run main.go
```

You'll see a prompt where you can ask questions:

```
=== Genkit RAG System ===
Type your questions (or 'quit' to exit)
========================

Query: What are Genkit flows?
Answer: [AI-generated response based on documentation]

Query: How do I create a tool?
Answer: [AI-generated response based on documentation]

Query: quit
Goodbye!
```

### Single Query Mode

Ask a single question and get an immediate answer:

```bash
go run main.go -query "What is RAG?"
```

### Index-Only Mode

Just index the documents without starting the query interface:

```bash
go run main.go -index
```

## How It Works

### 1. Document Indexing

The system reads all `.md` files from the `docs/` directory, converts them into vector embeddings, and stores them in a local vector database:

```go
indexer, retriever, err := localvec.Init(ctx, localvec.Config{Path: "./rag_store"})
```

### 2. Query Processing

When you ask a question:
1. The query is converted to a vector embedding
2. The system retrieves the most relevant documents using similarity search
3. Retrieved documents are added as context to the prompt

### 3. Answer Generation

The context and query are sent to Google's Gemini model:

```go
model := genkit.LookupModel(ctx, "googleai/gemini-2.0-flash-exp")
response, err := model.Generate(ctx, genkit.WithMessages(...))
```

### 4. RAG Flow

The entire process is wrapped in a Genkit Flow for observability and potential deployment:

```go
ragFlow := genkit.DefineFlow(ctx, "ragQuery", queryRAG)
result, err := ragFlow.Run(ctx, userQuery)
```

## Adding Your Own Documentation

1. Create markdown files in the `docs/` directory:
```bash
echo "# My Custom Doc" > docs/my-doc.md
echo "Content goes here..." >> docs/my-doc.md
```

2. Run the application to automatically index new files:
```bash
go run main.go
```

## Configuration

### Environment Variables

- `GEMINI_API_KEY`: Your Google Gemini API key (required)

### Command-Line Flags

- `-index`: Only index documents and exit
- `-query "your question"`: Run a single query and exit

### Customization

You can modify the following in `main.go`:

- **Vector Store Path**: Change `./rag_store` to your preferred location
- **AI Model**: Switch from `gemini-2.0-flash-exp` to other Gemini models
- **Document Path**: Change `docs/*.md` to index different file types or locations
- **Context Size**: Adjust the number of retrieved documents (currently top 3)

## Example Queries

Try asking these questions:

- "What are Genkit flows and how do I use them?"
- "Explain how to create a tool in Genkit"
- "What is RAG and what are its benefits?"
- "How does the RAG pipeline work?"
- "What are best practices for implementing RAG?"

## Building for Production

### Compile the Application

```bash
go build -o genkit-rag main.go
```

### Run the Binary

```bash
./genkit-rag
```

### Docker Deployment

Create a `Dockerfile`:

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o genkit-rag main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/genkit-rag .
COPY --from=builder /app/docs ./docs
ENV GEMINI_API_KEY=""
CMD ["./genkit-rag"]
```

Build and run:

```bash
docker build -t genkit-rag .
docker run -e GEMINI_API_KEY=your-key genkit-rag
```

## Production Considerations

For production use, consider:

1. **Vector Database**: Replace `localvec` with a production vector store like:
   - Pinecone
   - Weaviate
   - Qdrant
   - PostgreSQL with pgvector

2. **Monitoring**: Add observability with:
   - OpenTelemetry for tracing
   - Prometheus for metrics
   - Structured logging

3. **Error Handling**: Implement retry logic and circuit breakers

4. **Rate Limiting**: Protect against API quota exhaustion

5. **Caching**: Cache frequently asked questions

6. **Security**: Validate inputs and sanitize outputs

## Troubleshooting

### "GEMINI_API_KEY not set" Warning

Set your API key:
```bash
export GEMINI_API_KEY=your-api-key
```

### "No markdown files found"

Ensure you have `.md` files in the `docs/` directory.

### "Model not found" Error

Check that you're using a valid Gemini model name. Available models:
- `googleai/gemini-2.0-flash-exp`
- `googleai/gemini-1.5-pro`
- `googleai/gemini-1.5-flash`

### Import Errors

Run `go mod tidy` to ensure all dependencies are installed.

## Learn More

- [Firebase Genkit Documentation](https://firebase.google.com/docs/genkit)
- [Genkit Go Documentation](https://firebase.google.com/docs/genkit-go/get-started-go)
- [Google Generative AI Plugin](https://firebase.google.com/docs/genkit-go/plugins/google-genai)
- [Genkit GitHub Repository](https://github.com/firebase/genkit)

## Why Genkit for Go?

Genkit brings production-ready AI capabilities to Go developers:

- **Type Safety**: Leverage Go's strong typing for reliable AI applications
- **Performance**: Built for Go's concurrency model and efficiency
- **Observability**: Built-in tracing and logging without extra setup
- **Flexibility**: Easy to extend with custom plugins and tools
- **Production Ready**: Used in production by Google and partners

## License

This project is open source and available under the MIT License.

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Support

For questions and support:
- Check the [Genkit documentation](https://firebase.google.com/docs/genkit)
- Open an issue in this repository
- Join the Genkit community discussions
