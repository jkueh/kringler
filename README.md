# kringler

'tis the season for randomly generated lists!

I tried to be clever and write something myself, and failed to catch an error I made - So here's a version of that code,
now with tests!

## Usage

Install the package from your Go module.

```sh
go get github.com/jkueh/kringler
```

Put the participants in `data/kringlers.txt`, with one distinct name per line.

```text
Foo
Bar
Baz
```

You can also pass the names to `kringler.NewFromList` or start with
`kringler.New` and add them with `AddKringler`.

`CreateLinearAssignments` makes one loop through the list. Each person gives
to the next person, and the last person gives to the first. Use
`ShuffleKringlers` before making assignments to randomize the order. Skip
the shuffle when you want to keep a predefined order.

### Generating Messages

Manually writing your Kris Kringle messages is a recipe for RSI, so let the library do it for you with some handy-dandy
templating!

Here's an example template stored in `data/template.txt` on the local filesystem:

```
Season's Greetings, {{ .Giver }}!

You have been ~randomly~ selected to participate in an exclusive, top-secret, invite-only Kris Kringle event.

You _should_ buy a present for: *{{ .Receiver }}*

After the events that transpired last year, I am legally obligated to remind you:
*Do not tell this person you are buying them a gift!*

Please note: The budget for your gift is $50.00, or the following local equivalents:
- MYR 140
- USD 30
- JPY 4,800
- EUR 30
- IDR 500,000

Failure to adhere to the budget may result in a lump (or lumps, depending on the extent of the breach) of coal in your stocking.

_Yours sincerely,_
_The Harbinger of Christmas_
_(Jordan)_
```

Pro-tip: Run your message through a spell checker - Don't be like me, sending out messages with the same typo.

Save the following as `main.go` and run `go run .` from the module directory.
`CreateMessagesForGivers` writes one file per assignment in the form
`messages/<Giver>.txt`. The library expects the output directory to exist.

```go
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/jkueh/kringler"
)

func main() {
	k := kringler.NewFromFile(filepath.Join("data", "kringlers.txt"))
	k.ShuffleKringlers()
	k.CreateLinearAssignments()

	outputDir := "messages"
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		log.Fatal(err)
	}
	templatePath := filepath.Join("data", "template.txt")
	k.CreateMessagesForGivers(templatePath, outputDir)
}
```

To handle assignments individually, replace the last call with a loop.
Use a condition on `assignment.Giver` if you only want to write certain
messages.

```go
for _, assignment := range k.Assignments {
	k.CreateMessageWithTemplate(assignment, templatePath, outputDir)
}
```
