package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	socket := flag.String("socket", "", "unix socket the tunnel delivers to")
	from := flag.String("from", "", "sender")
	recipient := flag.String("rcpt", "", "recipient")
	subject := flag.String("subject", "", "subject, delivery is skipped when empty")
	body := flag.String("body", "", "message body")
	repeat := flag.Int("repeat", 1, "how many lines the body is repeated to")
	proxy := flag.String("proxy", "", "client address sent in a PROXY v2 header before the greeting")
	starttls := flag.Bool("starttls", false, "upgrade to tls before delivering")
	var headers []string
	flag.Func("header", "extra header line, repeatable", func(value string) error {
		headers = append(headers, value)
		return nil
	})
	flag.Parse()

	if *socket == "" || *from == "" || *recipient == "" {
		fmt.Fprintln(os.Stderr, "socket, from and rcpt are required")
		os.Exit(2)
	}

	session, err := Dial(*socket, *proxy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot reach %s: %v\n", *socket, err)
		os.Exit(1)
	}
	defer session.Close()

	if *starttls {
		if err := session.StartTls(); err != nil {
			fmt.Print(session.Transcript())
			fmt.Fprintf(os.Stderr, "starttls failed: %v\n", err)
			os.Exit(1)
		}
	}

	text := *body
	if *repeat > 1 {
		text = strings.TrimSuffix(strings.Repeat(*body+"\n", *repeat), "\n")
	}

	deliverErr := session.Deliver(*from, *recipient, *subject, text, headers)
	fmt.Print(session.Transcript())
	if deliverErr != nil {
		fmt.Fprintf(os.Stderr, "conversation failed: %v\n", deliverErr)
		os.Exit(1)
	}
}
