package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	client := &http.Client{Timeout: 2 * time.Minute}
	if err := run(client, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run(client *http.Client, args []string) error {
	opts, err := parseFlags(args)
	if err != nil {
		return err
	}
	if err := bundleKernel(client, opts); err != nil {
		return fmt.Errorf("%s: %w", opts.kernel, err)
	}
	return nil
}
