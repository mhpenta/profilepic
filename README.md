# profilepic

Go library for generating anonymous profile pictures (identicons) similar to GitHub.

## Installation

```bash
go get github.com/mhpenta/profilepic
```

## Usage

### Library

```go
import "github.com/mhpenta/profilepic"

gen := profilepic.NewGenerator()
img := gen.Generate("user@example.com")
```

### CLI

```bash
go build -o bin/profilepic ./cmd/profilepic
./bin/profilepic -input "user@example.com" -output profile.png
```

## Features

- Deterministic generation from input strings
- Curated color palette
- Quality-scored pattern selection
- 460×460px output (GitHub default)
- 5×5 grid with vertical symmetry

## License

MIT
