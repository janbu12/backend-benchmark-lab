package main

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
        "encoding/json"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var db *pgxpool.Pool
var rdb *redis.Client

func main() {
	var err error

	db, err = pgxpool.New(ctx, "postgres://mizan:secret@127.0.0.1:5433/labdb?pool_max_conns=20")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rdb = redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   0,
	})

	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	app.Get("/", root)
	app.Get("/cpu", cpu)
	app.Get("/big", big)
	app.Get("/products", products)
	app.Get("/products/search", productsSearch)
	app.Get("/products/heavy", productsHeavy)
	app.Get("/products/stats", productsStats)
	app.Post("/orders", orders)

	log.Fatal(app.Listen(":3001"))
}

func root(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Hello from Go Fiber",
		"status":  "ok",
	})
}

func cpu(c *fiber.Ctx) error {
	hash := sha512.Sum512([]byte(strings.Repeat("benchmark", 10000)))

	return c.JSON(fiber.Map{
		"hash": hex.EncodeToString(hash[:]),
	})
}

func big(c *fiber.Ctx) error {
	data := make([]fiber.Map, 5000)

	for i := range data {
		data[i] = fiber.Map{
			"id":       i,
			"name":     "Product",
			"price":    i * 1000,
			"category": "benchmark",
		}
	}

	return c.JSON(data)
}

func products(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 50)

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 1
	}

	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	rows, err := db.Query(
		ctx,
		`
		SELECT id, name, category, price, stock, created_at
		FROM products
		ORDER BY id
		LIMIT $1 OFFSET $2
		`,
		limit,
		offset,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	data := make([]fiber.Map, 0, limit)

	for rows.Next() {
		var id, price, stock int
		var name, category string
		var createdAt time.Time

		if err := rows.Scan(&id, &name, &category, &price, &stock, &createdAt); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		data = append(data, fiber.Map{
			"id":         id,
			"name":       name,
			"category":   category,
			"price":      price,
			"stock":      stock,
			"created_at": createdAt,
		})
	}

	return c.JSON(fiber.Map{
		"page":  page,
		"limit": limit,
		"count": len(data),
		"data":  data,
	})
}

func productsSearch(c *fiber.Ctx) error {
	category := c.Query("category", "electronics")
	limit := c.QueryInt("limit", 50)

	if limit < 1 {
		limit = 1
	}

	if limit > 100 {
		limit = 100
	}

	rows, err := db.Query(
		ctx,
		`
		SELECT id, name, category, price, stock, created_at
		FROM products
		WHERE category = $1
		ORDER BY id DESC
		LIMIT $2
		`,
		category,
		limit,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	data := make([]fiber.Map, 0, limit)

	for rows.Next() {
		var id, price, stock int
		var name, cat string
		var createdAt time.Time

		if err := rows.Scan(&id, &name, &cat, &price, &stock, &createdAt); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		data = append(data, fiber.Map{
			"id":         id,
			"name":       name,
			"category":   cat,
			"price":      price,
			"stock":      stock,
			"created_at": createdAt,
		})
	}

	return c.JSON(fiber.Map{
		"category": category,
		"count":    len(data),
		"data":     data,
	})
}

func productsHeavy(c *fiber.Ctx) error {
	rows, err := db.Query(
		ctx,
		`
		SELECT
		  category,
		  COUNT(*)::INT AS total_products,
		  AVG(price)::INT AS avg_price,
		  SUM(stock)::INT AS total_stock,
		  MAX(price)::INT AS max_price,
		  MIN(price)::INT AS min_price
		FROM products
		GROUP BY category
		ORDER BY avg_price DESC
		`,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	data := []fiber.Map{}

	for rows.Next() {
		var category string
		var totalProducts, avgPrice, totalStock, maxPrice, minPrice int

		if err := rows.Scan(&category, &totalProducts, &avgPrice, &totalStock, &maxPrice, &minPrice); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		data = append(data, fiber.Map{
			"category":       category,
			"total_products": totalProducts,
			"avg_price":      avgPrice,
			"total_stock":    totalStock,
			"max_price":      maxPrice,
			"min_price":      minPrice,
		})
	}

	return c.JSON(fiber.Map{
		"source": "database",
		"data":   data,
	})
}

func productsStats(c *fiber.Ctx) error {
	cacheKey := "products:stats"

	cached, err := rdb.Get(ctx, cacheKey).Result()
	if err == nil {
		return c.SendString(`{"source":"cache","data":` + cached + `}`)
	}

	rows, err := db.Query(
		ctx,
		`
		SELECT
		  category,
		  COUNT(*)::INT AS total_products,
		  AVG(price)::INT AS avg_price,
		  SUM(stock)::INT AS total_stock
		FROM products
		GROUP BY category
		ORDER BY total_products DESC
		`,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	data := []fiber.Map{}

	for rows.Next() {
		var category string
		var totalProducts, avgPrice, totalStock int

		if err := rows.Scan(&category, &totalProducts, &avgPrice, &totalStock); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		data = append(data, fiber.Map{
			"category":       category,
			"total_products": totalProducts,
			"avg_price":      avgPrice,
			"total_stock":    totalStock,
		})
	}

	jsonBytes, err := json.Marshal(data)
	if err == nil {
		_ = rdb.Set(ctx, cacheKey, string(jsonBytes), 30*time.Second).Err()
	}

	return c.JSON(fiber.Map{
		"source": "database",
		"data":   data,
	})
}

func orders(c *fiber.Ctx) error {
	_, err := db.Exec(
		ctx,
		`
		INSERT INTO products (name, category, price, stock)
		VALUES (
		  md5(random()::text),
		  'stress',
		  (random() * 100000)::INT,
		  (random() * 100)::INT
		)
		`,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
	})
}

var _ = strconv.Itoa
