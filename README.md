# First Words

- I actually do not know much about GoLang, I work mostly Rust for almost 2 years by now. Alot of library choice I pick relate to Rust (`pgx` as `sqlx` in Rust, problems that `pgx` here do not have test function like Rust does), also there a lot of question come up like `Mutex` in Go work compare to Rust, would it equivalent to `std Mutex` or `tokio Mutex`. But working multiple language I mostly do translate stuff like this.
- The GoLang probably have a downsite for me that I need to handle error explicitly. At least Rust is somewhat bloat now; they bloat like node now, but not as bloat. But Go std have a lot of stuff.

# About Project (What done and what not? and architecture decision)

- The main design in [Architecture diagram](docs/hld.png) also there a excalidraw one could be view in browser
- How to run?

```cmd
docker compose up --build
```

- Payload in [Payload](docs/yaak.cdms.json): Not sure if other app like Postman could load this, the json was export from yaak.

## API Contract

- `GET /items`: Get all the item from database
- `POST /upload`: Upload an excel file -> Application process and parse the file -> Import/Update database
- `POST /dev/seed`: Seed fake data into db, max: 1000 records

### What done:

- Database schema
- Containerized
- The items endpoint just GET all, and upload

### What not done:

- Interation tests: this should have test with interaction from data to db.
- Graceful shut down: when application close, the app should sending a stop signal, stop recieving more outbound requests
- Circuit breaker: when the app crash, or something happened, it should tell other service to stop sending more signmal.
- Correct logging: need for metrics, logs,...
- API just show generic message instead detail message from app-logs
- Correctness/Concurrency: partly
  - The original plan, I was planning `idempotency key` with the `file hash`, so a client uploading multiple file same name, the backend only process the file once. It reject and return `409` after.
  - The current implementation, it could handle multiple file at same time, it act something like: the first doc win, insert -> 2nd, go to. If duplication, update instead.
  - I also have another concurrency concept which needing to check version of an excel file. If older version -> reject
- Load test via k6
- Paging the items

### Architect and library:

- Go 1.27. Well why? Due to Go have a rich std like I said, and it somewhat relate and simplier than Rust . (For Java, I need to wire up LSP and DAP to the editor, so...)
- `pgx` Why? Rust sqlx relative. Write the query yourself -> more control (Compare to ORM)
- `excelize` parse and interact with excel
- `gofakeit` fake data

### Project structure summary:

- [repositories](repositories): contain how model should act
- [services](services): business logic for handler
- [routes](routes): handler
