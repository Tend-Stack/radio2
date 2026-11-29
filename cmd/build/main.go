// Command build generates the Radio 2.0 static website.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Tend-Stack/radio2-web/internal/site"
)

func main() {
	specDir := flag.String("spec", "../spec", "path to the specification folder")
	contentDir := flag.String("content", "content", "path to the site's own pages")
	outDir := flag.String("out", "public", "output directory (emptied first)")
	flag.Parse()

	n, err := site.Build(site.Options{SpecDir: *specDir, ContentDir: *contentDir, OutDir: *outDir})
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
	fmt.Printf("built %d pages into %s\n", n, *outDir)
}
