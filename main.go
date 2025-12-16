// main.go
package main

import (
    "bufio"
    "context"
    "flag"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "strings"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/googlegenai"
    "github.com/firebase/genkit/go/plugins/localvec"
)

var (
    indexOnly = flag.Bool("index", false, "Only index documents and exit")
    query     = flag.String("query", "", "Query to run against the RAG system")
)

var (
    g         *genkit.Genkit
    docStore  *localvec.DocStore
    retriever ai.Retriever
)

func main() {
    flag.Parse()

    // Check for API key
    if os.Getenv("GEMINI_API_KEY") == "" {
        log.Println("Warning: GEMINI_API_KEY not set. Set it with: export GEMINI_API_KEY=your-api-key")
    }

    ctx := context.Background()

    // Initialize Genkit with Google AI plugin
    g = genkit.Init(ctx, genkit.WithPlugins(&googlegenai.GoogleAI{}))

    // Initialize localvec plugin
    if err := localvec.Init(); err != nil {
        log.Fatalf("Failed to init localvec: %v", err)
    }

    // Define retriever with embedder
    var err error
    docStore, retriever, err = localvec.DefineRetriever(
        g,
        "docRetriever",
        localvec.Config{
            Embedder: googlegenai.GoogleAIEmbedder(g, "text-embedding-004"),
        },
        nil, // RetrieverOptions
    )
    if err != nil {
        log.Fatalf("Failed to define retriever: %v", err)
    }

    // Index documentation files
    indexDocs(ctx)

    if *indexOnly {
        log.Println("Indexing complete. Exiting.")
        return
    }

    // Define RAG flow
    ragFlow := genkit.DefineFlow(g, "ragQuery", queryRAG)

    // Handle query modes
    if *query != "" {
        // Single query mode
        result, err := queryRAG(ctx, *query)
        if err != nil {
            log.Fatalf("Query failed: %v", err)
        }
        fmt.Printf("\nAnswer: %s\n", result)
    } else {
        // Interactive mode
        runInteractive(ctx, ragFlow)
    }
}

func indexDocs(ctx context.Context) {
    log.Println("Indexing documents...")

    files, err := filepath.Glob("docs/*.md")
    if err != nil {
        log.Fatalf("Failed to find doc files: %v", err)
    }

    if len(files) == 0 {
        log.Println("No markdown files found in docs/ directory")
        return
    }

    var docs []*ai.Document
    for _, file := range files {
        content, err := os.ReadFile(file)
        if err != nil {
            log.Printf("Failed to read %s: %v", file, err)
            continue
        }

        metadata := map[string]any{
            "source": filepath.Base(file),
            "path":   file,
        }

        doc := ai.DocumentFromText(string(content), metadata)
        docs = append(docs, doc)
        log.Printf("Indexed: %s (%d bytes)", file, len(content))
    }

    // Index documents into the vector store
    err = localvec.Index(ctx, docs, docStore)
    if err != nil {
        log.Fatalf("Failed to index documents: %v", err)
    }

    log.Printf("Indexing complete. Total documents: %d\n", len(docs))
}

func queryRAG(ctx context.Context, query string) (string, error) {
    log.Printf("Processing query: %s\n", query)

    // Create retrieval request with the query
    req := &ai.RetrieverRequest{
        Query: ai.DocumentFromText(query, nil),
    }

    // Retrieve relevant documents
    resp, err := retriever.Retrieve(ctx, req)
    if err != nil {
        return "", fmt.Errorf("retrieval failed: %w", err)
    }

    if len(resp.Documents) == 0 {
        return "No relevant documents found for your query.", nil
    }

    log.Printf("Retrieved %d relevant documents\n", len(resp.Documents))

    // Generate answer using retrieved documents
    response, err := genkit.Generate(ctx, g,
        ai.WithModelName("googleai/gemini-2.0-flash-exp"),
        ai.WithDocs(resp.Documents...),
        ai.WithSystem("You are a helpful assistant that answers questions based on the provided documentation. Be concise and accurate."),
        ai.WithPrompt(query),
    )
    if err != nil {
        return "", fmt.Errorf("generation failed: %w", err)
    }

    return response.Text(), nil
}

func runInteractive(ctx context.Context, flow any) {
    fmt.Println("\n=== Genkit RAG System ===")
    fmt.Println("Type your questions (or 'quit' to exit)")
    fmt.Println("========================\n")

    scanner := bufio.NewScanner(os.Stdin)

    for {
        fmt.Print("Query: ")
        if !scanner.Scan() {
            break
        }

        input := strings.TrimSpace(scanner.Text())

        if input == "" {
            continue
        }

        if strings.ToLower(input) == "quit" || strings.ToLower(input) == "exit" {
            fmt.Println("Goodbye!")
            break
        }

        // Call queryRAG directly instead of using flow.Run
        result, err := queryRAG(ctx, input)
        if err != nil {
            fmt.Printf("Error: %v\n\n", err)
            continue
        }

        fmt.Printf("\nAnswer: %s\n\n", result)
    }
}
