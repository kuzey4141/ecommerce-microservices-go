package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v7/esapi"
)

func createTable() {
	query := `CREATE TABLE IF NOT EXISTS products (id SERIAL PRIMARY KEY, name TEXT NOT NULL, price NUMERIC(10, 2) NOT NULL);`
	db.Exec(query)
}

func addProductHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed", http.StatusMethodNotAllowed)
		return
	}

	var p Product
	json.NewDecoder(r.Body).Decode(&p)

	sqlStatement := `INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id`
	id := 0
	err := db.QueryRow(sqlStatement, p.Name, p.Price).Scan(&id)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	p.ID = id

	rdb.Del(ctx, "products_list")

	body, _ := json.Marshal(p)

	req := esapi.IndexRequest{
		Index:      "products",
		DocumentID: fmt.Sprintf("%d", p.ID),
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}
	req.Do(context.Background(), es)
	fmt.Println("🔍 Product indexed in Elasticsearch:", p.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func listProductsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	val, err := rdb.Get(ctx, "products_list").Result()
	if err == nil {
		w.Write([]byte(val))
		return
	}

	rows, _ := db.Query("SELECT id, name, price FROM products")
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Price)
		products = append(products, p)
	}

	jsonBytes, _ := json.Marshal(products)
	rdb.Set(ctx, "products_list", jsonBytes, 10*time.Second)

	w.Write(jsonBytes)
}

func searchProductHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	searchQuery := fmt.Sprintf(`{
		"query": {
			"match": {
				"name": {
					"query": "%s",
					"fuzziness": "AUTO"
				}
			}
		}
	}`, query)

	res, err := es.Search(
		es.Search.WithContext(context.Background()),
		es.Search.WithIndex("products"),
		es.Search.WithBody(strings.NewReader(searchQuery)),
	)
	if err != nil {
		http.Error(w, "Search error", 500)
		return
	}
	defer res.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(res.Body).Decode(&result)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result["hits"].(map[string]interface{})["hits"])
}
