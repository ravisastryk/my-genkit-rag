# Genkit Flows

## What are Flows?

Flows are the core building blocks of Genkit applications. A flow is a strongly-typed, observable function that can be deployed as a web API endpoint.

## Key Features

- **Type Safety**: Flows are fully typed with input and output schemas
- **Observability**: Automatic tracing and logging for debugging
- **Deployable**: Can be deployed as HTTP endpoints
- **Composable**: Flows can call other flows

## Creating a Flow

```go
flow := genkit.DefineFlow(ctx, "myFlow", func(ctx context.Context, input string) (string, error) {
    result, err := processData(input)
    return result, err
})
```

## Running Flows

Flows can be executed locally:

```go
result, err := flow.Run(ctx, "input data")
```

Or called via HTTP when deployed:

```bash
curl -X POST http://localhost:3400/myFlow -d '{"data": "input"}'
```

## Best Practices

1. Keep flows focused on a single responsibility
2. Use schemas for validation
3. Handle errors gracefully
4. Add meaningful logging
5. Test flows in isolation
