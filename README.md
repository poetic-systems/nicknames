# nicknames

A Go module providing a lookup for nicknames, generated from the [carltonnorthern/nicknames](https://github.com/carltonnorthern/nicknames) dataset.

Please keep in mind that the underlying data was generated from geneological sources. The nick names reported here therefore reflect that
use case. For a patient matching use case a more strict definition may be more appropriate. Future versions of this library - or a fork thereof
are likely to take this in to account.

## Installation

```bash
go get github.com/poetic-systems/nicknames
```

## Usage

```go
import "github.com/poetic-systems/nicknames"

func main() {
    nicks := nicknames.GetNicknames("aaron")
    // returns []string{"erin", "ron", "ronnie"}
    // lookup ignores case and surrounding whitespace: "Aaron" gives the same result
}
```

## Generating Data

The data is generated from the source repository. To update the nicknames:

```bash
go run cmd/generate/main.go
```

This will update `nicknames_data.go`.
