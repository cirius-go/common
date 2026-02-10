# Common

`common` is a Go utility library that provides standardized interfaces and implementations for cross-cutting concerns such as logging, internationalization (i18n), validation, and error handling. It aims to define clear contracts for these services, promoting modularity and consistency across your Go applications.

## Features

*   **Contracts**: Defines generic interfaces for:
    *   `Logger`: Structured logging with level control.
    *   `I18n`: Internationalization and message localization.
    *   `Validator`: Data validation.
*   **Logger Implementation**: A concrete implementation of the `Logger` interface using Go's structured logging library `log/slog`.
    *   Supports `JSON` and `Text` formats.
    *   Configurable log levels (`Debug`, `Info`, `Warn`, `Error`).

## Requirements

*   Go 1.25 or higher

## Installation

```bash
go get github.com/cirius-go/common
```

## Usage

### Logger

The `logger` package provides a wrapper around `log/slog` that satisfies the `common.Logger` interface.

```go
package main

import (
	"os"

	"github.com/cirius-go/common/logger"
)

func main() {
	// Create a new logger writing to stdout in JSON format at Info level
	log := logger.New(os.Stdout, logger.FormatJSON, logger.LevelInfo)

	// Log messages
	log.Info("Application started")
	log.Debug("This will not be printed because level is Info")
	
	// Structured logging with context
	log.With("request_id", "12345").Info("Processing request")

	// Formatted logging
	log.Warnf("Disk usage is at %d%%", 90)
}
```

### Contracts

The core of this library is `contract.go`, which defines interfaces to decouple your application from specific implementations.

#### Logger

`common.Logger` defines a standard logging interface with support for levels (`Info`, `Warn`, `Debug`, `Error`), formatting (`Infof`, etc.), and context (`With`). It uses `int` to represent log levels.

#### I18n

`common.I18n` defines a contract for internationalization.
*   `Localize`: Translates a message based on a language tag and an `I18nParam` struct (which includes MessageID, template data, plural count, and helper functions).
*   `LoadMessageFile`: Loads translation files from a filesystem.

#### Validator

`common.Validator` defines a contract for struct and variable validation, abstracting libraries like `go-playground/validator`.

Example of how you might define a service using these contracts:

```go
package main

import (
	"github.com/cirius-go/common"
)

type Service struct {
	logger    common.Logger
	validator common.Validator
	i18n      common.I18n
}
```

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License

[MIT](LICENSE)
