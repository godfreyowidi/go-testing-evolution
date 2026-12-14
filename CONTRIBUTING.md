# Contributing

Contributions are welcome. To propose a change:

1. Fork the repository and create a feature branch.
2. Make your change and add or update tests.
3. Run the checks locally:

   ```bash
   gofmt -w .
   go vet ./...
   go build ./...
   go test -race -shuffle=on -count=1 -tags=integration ./...
   ```

4. For changes to tested behaviour, run mutation testing when practical:

   ```bash
   gremlins unleash --tags integration
   ```

5. Open a pull request describing the change and the tests you ran.

Please keep examples reproducible, avoid committing generated files or local database state, and do not include credentials or personal secrets.
