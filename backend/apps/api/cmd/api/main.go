package main

import (
	"log"

	_ "knova/backend/infra/db"
	_ "knova/backend/modules/agent"
	_ "knova/backend/modules/asset"
	_ "knova/backend/modules/compile"
	_ "knova/backend/modules/workspace"
)

func main() {
	// TODO: wire workspace, asset, agent, compile, and infra dependencies and start HTTP server.
	log.Println("knova-api skeleton")
}
