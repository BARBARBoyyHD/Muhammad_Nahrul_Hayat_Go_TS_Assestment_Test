package main

import (
	"flag"
	"fmt"
	"backend/internal/config"
	"backend/internal/db/script"
	"backend/internal/middleware"
	"backend/internal/router"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	migrate := flag.Bool("migrate", false, "run pending migrations and exit")
	rollback := flag.Int("rollback", -1, "rollback N migrations (0 = all)")
	flag.Parse()

	godotenv.Load()

	config.InitDB()

	if *migrate {
		config.RunMigrations()
		log.Println("Migration complete")
		return
	}

	if *rollback >= 0 {
		if err := script.RollbackDB(config.DB, *rollback); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		log.Println("Rollback complete")
		return
	}

	if os.Getenv("AUTO_MIGRATE") == "true" {
		config.RunMigrations()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World")
	})
	router.VoucherRoutes(config.DB, mux)

	addr := ":8080"
	log.Printf("http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, middleware.Logger(middleware.Recovery(mux))))
}
