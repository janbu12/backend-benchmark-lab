const fastify = require("fastify")({
  logger: false,
});

const crypto = require("crypto");
const { Pool } = require("pg");
const Redis = require("ioredis");

const pool = new Pool({
  host: "127.0.0.1",
  port: 5433,
  user: "mizan",
  password: "secret",
  database: "labdb",
  max: 20,
});

const redis = new Redis({
  host: "127.0.0.1",
  port: 6379,
});

// 1. Basic JSON
fastify.get("/", async () => {
  return {
    message: "Hello from Fastify",
    status: "ok",
  };
});

// 2. CPU test
fastify.get("/cpu", async () => {
  const hash = crypto
    .createHash("sha512")
    .update("benchmark".repeat(10000))
    .digest("hex");

  return { hash };
});

// 3. Big JSON in-memory
fastify.get("/big", async () => {
  const data = [];

  for (let i = 0; i < 5000; i++) {
    data.push({
      id: i,
      name: "Product",
      price: i * 1000,
      category: "benchmark",
    });
  }

  return data;
});

// 4. PostgreSQL pagination
fastify.get("/products", async (request) => {
  const page = Math.max(parseInt(request.query.page || "1", 10), 1);
  const limit = Math.min(
    Math.max(parseInt(request.query.limit || "50", 10), 1),
    100
  );
  const offset = (page - 1) * limit;

  const result = await pool.query(
    `
    SELECT id, name, category, price, stock, created_at
    FROM products
    ORDER BY id
    LIMIT $1 OFFSET $2
    `,
    [limit, offset]
  );

  return {
    page,
    limit,
    count: result.rowCount,
    data: result.rows,
  };
});

// 5. PostgreSQL indexed search
fastify.get("/products/search", async (request) => {
  const category = request.query.category || "electronics";
  const limit = Math.min(
    Math.max(parseInt(request.query.limit || "50", 10), 1),
    100
  );

  const result = await pool.query(
    `
    SELECT id, name, category, price, stock, created_at
    FROM products
    WHERE category = $1
    ORDER BY id DESC
    LIMIT $2
    `,
    [category, limit]
  );

  return {
    category,
    count: result.rowCount,
    data: result.rows,
  };
});

// 6. PostgreSQL heavy aggregate tanpa cache
fastify.get("/products/heavy", async () => {
  const result = await pool.query(`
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
  `);

  return {
    source: "database",
    data: result.rows,
  };
});

// 7. PostgreSQL aggregate + Redis cache
fastify.get("/products/stats", async () => {
  const cacheKey = "products:stats";

  const cached = await redis.get(cacheKey);

  if (cached) {
    return {
      source: "cache",
      data: JSON.parse(cached),
    };
  }

  const result = await pool.query(`
    SELECT
      category,
      COUNT(*)::INT AS total_products,
      AVG(price)::INT AS avg_price,
      SUM(stock)::INT AS total_stock
    FROM products
    GROUP BY category
    ORDER BY total_products DESC
  `);

  await redis.set(cacheKey, JSON.stringify(result.rows), "EX", 30);

  return {
    source: "database",
    data: result.rows,
  };
});

// 8. PostgreSQL write test
fastify.post("/orders", async () => {
  await pool.query(`
    INSERT INTO products (name, category, price, stock)
    VALUES (
      md5(random()::text),
      'stress',
      (random() * 100000)::INT,
      (random() * 100)::INT
    )
  `);

  return {
    success: true,
  };
});

const start = async () => {
  try {
    await fastify.listen({
      port: 3000,
      host: "0.0.0.0",
    });

    console.log("Fastify benchmark API running on http://0.0.0.0:3000");
  } catch (err) {
    console.error(err);
    process.exit(1);
  }
};

start();
