package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/mnah05/intern-proj/internal/api"
)

func main() {
	http.HandleFunc("/graduates/search", api.Handler)

	addr := ":8080"
	fmt.Println("Server running on http://localhost" + addr)
	fmt.Println("Example:")
	fmt.Println(`  curl -X POST http://localhost:8080/graduates/search \`)
	fmt.Println(`    -H "Content-Type: application/json" \`)
	fmt.Println(`    -d '{"university":"DIT","graduation_year":2025}'`)

	log.Fatal(http.ListenAndServe(addr, nil))
}
