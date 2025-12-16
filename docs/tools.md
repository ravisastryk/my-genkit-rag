# Genkit Tools

## Overview

Tools extend Genkit's capabilities by allowing AI models to perform actions like API calls, database queries, or custom functions.

## Tool Definition

Tools are defined with a clear schema:

```go
tool := genkit.DefineTool(ctx, "searchDatabase",
    func(ctx context.Context, input SearchInput) (SearchOutput, error) {
        // Tool implementation
        return results, nil
    },
)
```

## Tool Components

### Input Schema
Defines what parameters the tool accepts.

### Output Schema
Defines what the tool returns.

### Action Function
The actual logic that gets executed.

## Using Tools with Models

Tools can be provided to AI models for function calling:

```go
response, err := model.Generate(ctx,
    genkit.WithMessages(messages),
    genkit.WithTools(tool1, tool2),
)
```

## Common Tool Patterns

1. **API Integration**: Call external REST APIs
2. **Database Operations**: Query or update databases
3. **File Operations**: Read/write files
4. **Calculations**: Perform complex computations
5. **Data Transformation**: Convert between formats

## Tool Best Practices

- Keep tools focused and single-purpose
- Validate inputs thoroughly
- Handle errors gracefully
- Document expected behavior
- Add retry logic for external calls
- Include timeout handling
