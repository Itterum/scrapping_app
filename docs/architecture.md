# Scraper Platform Architecture

The MVP follows this flow:

```text
Go API -> MongoDB -> Go Scheduler -> Kafka parse.jobs -> Bun Worker -> Kafka parse.results -> Go Result Processor -> MongoDB results
```

Go services own orchestration, persistent state, validation, and result processing. The Bun worker owns only job execution and raw extraction through a `BrowserRunner` boundary. MongoDB stores configured sources, jobs, runs, results, and errors. Kafka transports work and result messages between independently runnable services.
