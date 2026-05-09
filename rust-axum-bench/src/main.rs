use axum::{
    extract::{Query, State},
    routing::{get, post},
    Json, Router,
};
use redis::AsyncCommands;
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};
use sha2::{Digest, Sha512};
use sqlx::{postgres::PgPoolOptions, PgPool};
use std::{net::SocketAddr, sync::Arc};

#[derive(Clone)]
struct AppState {
    db: PgPool,
    redis: redis::Client,
}

#[derive(Deserialize)]
struct ProductQuery {
    page: Option<i64>,
    limit: Option<i64>,
}

#[derive(Deserialize)]
struct SearchQuery {
    category: Option<String>,
    limit: Option<i64>,
}

#[derive(Serialize, sqlx::FromRow)]
struct Product {
    id: i32,
    name: String,
    category: String,
    price: i32,
    stock: i32,
    created_at: chrono::NaiveDateTime,
}

async fn root() -> Json<Value> {
    Json(json!({
        "message": "Hello from Rust Axum",
        "status": "ok"
    }))
}

async fn cpu() -> Json<Value> {
    let mut hasher = Sha512::new();
    hasher.update("benchmark".repeat(10000).as_bytes());
    let hash = hex::encode(hasher.finalize());

    Json(json!({ "hash": hash }))
}

async fn big() -> Json<Value> {
    let mut data = Vec::with_capacity(5000);

    for i in 0..5000 {
        data.push(json!({
            "id": i,
            "name": "Product",
            "price": i * 1000,
            "category": "benchmark"
        }));
    }

    Json(json!(data))
}

async fn products(
    State(state): State<Arc<AppState>>,
    Query(query): Query<ProductQuery>,
) -> Json<Value> {
    let page = query.page.unwrap_or(1).max(1);
    let limit = query.limit.unwrap_or(50).clamp(1, 100);
    let offset = (page - 1) * limit;

    let rows = sqlx::query_as::<_, Product>(
        r#"
        SELECT id, name, category, price, stock, created_at
        FROM products
        ORDER BY id
        LIMIT $1 OFFSET $2
        "#,
    )
    .bind(limit)
    .bind(offset)
    .fetch_all(&state.db)
    .await
    .unwrap();

    Json(json!({
        "page": page,
        "limit": limit,
        "count": rows.len(),
        "data": rows
    }))
}

async fn products_search(
    State(state): State<Arc<AppState>>,
    Query(query): Query<SearchQuery>,
) -> Json<Value> {
    let category = query.category.unwrap_or_else(|| "electronics".to_string());
    let limit = query.limit.unwrap_or(50).clamp(1, 100);

    let rows = sqlx::query_as::<_, Product>(
        r#"
        SELECT id, name, category, price, stock, created_at
        FROM products
        WHERE category = $1
        ORDER BY id DESC
        LIMIT $2
        "#,
    )
    .bind(&category)
    .bind(limit)
    .fetch_all(&state.db)
    .await
    .unwrap();

    Json(json!({
        "category": category,
        "count": rows.len(),
        "data": rows
    }))
}

async fn products_heavy(State(state): State<Arc<AppState>>) -> Json<Value> {
    let rows = sqlx::query!(
        r#"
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
        "#
    )
    .fetch_all(&state.db)
    .await
    .unwrap();

    let data: Vec<Value> = rows
        .into_iter()
        .map(|row| {
            json!({
                "category": row.category,
                "total_products": row.total_products,
                "avg_price": row.avg_price,
                "total_stock": row.total_stock,
                "max_price": row.max_price,
                "min_price": row.min_price
            })
        })
        .collect();

    Json(json!({
        "source": "database",
        "data": data
    }))
}

async fn products_stats(State(state): State<Arc<AppState>>) -> Json<Value> {
    let cache_key = "products:stats";

    let mut conn = state.redis.get_multiplexed_async_connection().await.unwrap();

    let cached: Option<String> = conn.get(cache_key).await.unwrap_or(None);

    if let Some(cached_data) = cached {
        let parsed: Value = serde_json::from_str(&cached_data).unwrap();

        return Json(json!({
            "source": "cache",
            "data": parsed
        }));
    }

    let rows = sqlx::query!(
        r#"
        SELECT
          category,
          COUNT(*)::INT AS total_products,
          AVG(price)::INT AS avg_price,
          SUM(stock)::INT AS total_stock
        FROM products
        GROUP BY category
        ORDER BY total_products DESC
        "#
    )
    .fetch_all(&state.db)
    .await
    .unwrap();

    let data: Vec<Value> = rows
        .into_iter()
        .map(|row| {
            json!({
                "category": row.category,
                "total_products": row.total_products,
                "avg_price": row.avg_price,
                "total_stock": row.total_stock
            })
        })
        .collect();

    let cache_value = serde_json::to_string(&data).unwrap();

    let _: () = conn.set_ex(cache_key, cache_value, 30).await.unwrap();

    Json(json!({
        "source": "database",
        "data": data
    }))
}

async fn orders(State(state): State<Arc<AppState>>) -> Json<Value> {
    sqlx::query(
        r#"
        INSERT INTO products (name, category, price, stock)
        VALUES (
          md5(random()::text),
          'stress',
          (random() * 100000)::INT,
          (random() * 100)::INT
        )
        "#,
    )
    .execute(&state.db)
    .await
    .unwrap();

    Json(json!({ "success": true }))
}

#[tokio::main]
async fn main() {
    let db = PgPoolOptions::new()
        .max_connections(20)
        .connect("postgres://mizan:secret@127.0.0.1:5433/labdb")
        .await
        .unwrap();

    let redis = redis::Client::open("redis://127.0.0.1:6379").unwrap();

    let state = Arc::new(AppState { db, redis });

    let app = Router::new()
        .route("/", get(root))
        .route("/cpu", get(cpu))
        .route("/big", get(big))
        .route("/products", get(products))
        .route("/products/search", get(products_search))
        .route("/products/heavy", get(products_heavy))
        .route("/products/stats", get(products_stats))
        .route("/orders", post(orders))
        .with_state(state);

    let addr = SocketAddr::from(([0, 0, 0, 0], 3002));
    let listener = tokio::net::TcpListener::bind(addr).await.unwrap();

    println!("Rust Axum benchmark API running on http://0.0.0.0:3002");

    axum::serve(listener, app).await.unwrap();
}
