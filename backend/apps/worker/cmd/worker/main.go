package main

import (
	"log"

	_ "knova/backend/infra/materialize"
	_ "knova/backend/modules/agent"
	_ "knova/backend/modules/asset"
	_ "knova/backend/modules/compile"
	_ "knova/backend/modules/workspace"
)

func main() {
	// TODO: wire async compile DAG and dual-channel materialization worker loop.
	log.Println("knova-worker skeleton")
}
