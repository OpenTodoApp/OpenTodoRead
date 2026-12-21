// Command gen makes a scale database in a folder: go run ./internal/scale/gen -plan ci -dir /tmp/read.
// The upgrade test runs it inside a checkout of the last release, so that release's store makes the database.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/scale"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func main() {
	name := flag.String("plan", "ci", "ci or full")
	dir := flag.String("dir", "", "the data folder to make, empty")
	flag.Parse()
	plan, ok := scale.Plans[*name]
	if !ok || *dir == "" {
		flag.Usage()
		os.Exit(2)
	}
	ctx := context.Background()
	st, err := store.Open(ctx, *dir)
	if err != nil {
		log.Fatal(err)
	}
	made, err := scale.Generate(ctx, st, plan, scale.End, func(s string) { log.Print(s) })
	if err != nil {
		log.Fatal(err)
	}
	if err := st.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d articles published, %d kept, %d marks, in %s\n", made.Published, made.Kept, made.Marks, made.Took.Round(time.Second))
}
