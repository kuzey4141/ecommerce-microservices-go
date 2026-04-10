package main

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Response struct {
	Mesaj string `json:"mesaj"`
	Durum string `json:"durum"`
}
