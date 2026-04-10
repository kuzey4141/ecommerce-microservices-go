package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/elastic/go-elasticsearch/v7"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

var db *sql.DB
var rdb *redis.Client
var es *elasticsearch.Client
var ctx = context.Background()

func main() {

	connStr := "postgres://user:password@localhost:5432/ecommerce_db?sslmode=disable"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Postgres error:", err)
	}

	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}
	es, err = elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatal("Failed to create Elasticsearch client:", err)
	}

	res, err := es.Info()
	if err != nil {
		log.Fatal("Failed to connect to Elasticsearch:", err)
	}
	defer res.Body.Close()
	fmt.Println(" Elasticsearch connection successful!")

	createTable()

	http.HandleFunc("/add-product", addProductHandler)
	http.HandleFunc("/products", listProductsHandler)
	http.HandleFunc("/search", searchProductHandler)

	fmt.Println(" Server ready -> http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
