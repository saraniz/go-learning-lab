# Phase 5 practice project

Run the developer utility toolkit from this `src` folder:

```text
go run ./developer-toolkit -tool upper -input "hello go"
go run ./developer-toolkit -tool words -input "learn Go one step at a time"
go run ./developer-toolkit -tool sort -input "8, 2, 5"
```

The toolkit uses command-line flags and standard-library packages. Run its table-driven tests with `go test ./...`.
