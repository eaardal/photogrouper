// Command photogrouper sorts a directory of photos into yyyy.mm.dd folders.
package main

import (
	"context"
	"os"

	"github.com/charmbracelet/log"
	"github.com/eaardal/photogrouper/internal/app"
)

func main() {
	if err := app.NewCommand().Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
