// freeze is change-freeze-as-code: it decides whether deploys are allowed right
// now from a YAML calendar of weekends, holidays and freeze windows (plus an
// active-incident override), and exits non-zero when frozen so CI can gate on it.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	f := flag.String("f", "freeze.yaml", "freeze policy file")
	at := flag.String("at", "", "evaluate at this RFC3339 time instead of now")
	incident := flag.Bool("active-incident", false, "treat an incident as in progress (always freezes)")
	quiet := flag.Bool("quiet", false, "print nothing; rely on the exit code")
	flag.Parse()

	b, err := os.ReadFile(*f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "freeze: read:", err)
		os.Exit(2)
	}
	p, err := ParsePolicy(b)
	if err != nil {
		fmt.Fprintln(os.Stderr, "freeze:", err)
		os.Exit(2)
	}

	now := time.Now()
	if *at != "" {
		now, err = time.Parse(time.RFC3339, *at)
		if err != nil {
			fmt.Fprintln(os.Stderr, "freeze: -at:", err)
			os.Exit(2)
		}
	}

	frozen, reason := p.Decision(now, *incident)
	if !*quiet {
		if frozen {
			fmt.Printf("FROZEN — %s\n", reason)
		} else {
			fmt.Printf("ALLOWED — %s\n", reason)
		}
	}
	if frozen {
		os.Exit(1) // non-zero so a CI step fails and blocks the deploy
	}
}
