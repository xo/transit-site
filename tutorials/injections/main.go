// Command injections parses a function of PostgreSQL whose body is in
// PL/pgSQL, and prints each layer of the text.
package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"strings"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/postgres/plpgsql"
	"github.com/xo/transit/grammars/postgres/postgres"
	"github.com/xo/transit/inject"
)

const src = `CREATE FUNCTION touch() RETURNS trigger AS $$
BEGIN
  NEW.placed := now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;`

func main() {
	// A configuration holds a language and its injection query. The
	// injection query of postgres gives the body of a function to the
	// language that the function names.
	configs := map[string]*inject.Config{}
	for name, g := range map[string]struct {
		language *transit.Language
		queries  embed.FS
	}{
		"postgres": {postgres.Language(), postgres.Queries},
		"plpgsql":  {plpgsql.Language(), plpgsql.Queries},
	} {
		query, err := g.queries.ReadFile("queries/injections.scm")
		if err != nil {
			log.Fatal(err)
		}
		config, err := inject.NewConfig(g.language, name, string(query))
		if err != nil {
			log.Fatal(err)
		}
		configs[name] = config
	}
	lookup := func(name string) (*inject.Config, bool) {
		config, ok := configs[name]
		return config, ok
	}

	// Layers parses the text, then each injection, as a layer of its own.
	layers, err := configs["postgres"].Layers(context.Background(), transit.NewParser(), []byte(src), lookup)
	if err != nil {
		log.Fatal(err)
	}
	for _, l := range layers {
		var texts []string
		for _, r := range l.Ranges {
			texts = append(texts, strings.TrimSpace(src[r.StartByte:min(r.EndByte, len(src))]))
		}
		fmt.Printf("depth %d %-8s %q\n", l.Depth, l.Name, texts)
	}
}
