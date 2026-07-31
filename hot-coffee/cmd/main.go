package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"hot-coffee/flag"
	"hot-coffee/internal/dal"
	handlers "hot-coffee/internal/handler"
	"hot-coffee/internal/service"
)

func main() {
	if err := flag.MyFlags(); err != nil {
		log.Fatalf("Flag error: %v\n", err)
	}

	// Use the validated flag values
	port := *flag.Address
	baseDir := *flag.Dir

	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		if err := os.Mkdir(baseDir, os.ModePerm); err != nil {
			log.Fatalf("Failed to create base directory '%s' : %v\n", baseDir, err)
		}
	}

	invRepo := dal.NewInventoryRepository(baseDir)
	inventoryService := service.NewInventoryService(invRepo)

	menRepo := dal.NewMenuRepository(baseDir)
	menuService := service.NewMenuService(menRepo)

	mux := http.NewServeMux()

	mux.Handle("/orders", &handlers.OrderHandler{BaseDir: baseDir}) // POST GET
	mux.Handle("/orders/", &handlers.OrderHandler{BaseDir: baseDir})
	mux.Handle("/orders/{id}", &handlers.OrderHandler{BaseDir: baseDir}) // GET PUT DELETE
	mux.Handle("/orders/{id}/", &handlers.OrderHandler{BaseDir: baseDir})
	mux.Handle("/orders/{id}/close", &handlers.OrderHandler{BaseDir: baseDir}) // POST
	mux.Handle("/orders/{id}/close/", &handlers.OrderHandler{BaseDir: baseDir})

	mux.Handle("/menu", &handlers.MenuHandler{Service: menuService}) // POST GET
	mux.Handle("/menu/", &handlers.MenuHandler{Service: menuService})
	mux.Handle("/menu/{id}", &handlers.MenuHandlerID{Service: menuService}) // GET PUT DELETE
	mux.Handle("/menu/{id}/", &handlers.MenuHandlerID{Service: menuService})

	mux.Handle("/inventory", &handlers.InventoryHandler{Service: inventoryService}) // POST GET
	mux.Handle("/inventory/", &handlers.InventoryHandler{Service: inventoryService})
	mux.Handle("/inventory/{id}", &handlers.InventoryHandlerID{Service: inventoryService}) // GET PUT DELETE
	mux.Handle("/inventory/{id}/", &handlers.InventoryHandlerID{Service: inventoryService})

	mux.Handle("/reports/total-sales", &handlers.ReportsHandler{BaseDir: baseDir}) // GET
	mux.Handle("/reports/total-sales/", &handlers.ReportsHandler{BaseDir: baseDir})
	mux.Handle("/reports/popular-items", &handlers.ReportsHandler{BaseDir: baseDir}) // GET
	mux.Handle("/reports/popular-items/", &handlers.ReportsHandler{BaseDir: baseDir})

	// Run the server
	fmt.Printf("Starting server on port %s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed to start: %v\n", err)
	}
}
