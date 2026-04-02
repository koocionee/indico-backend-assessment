CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name TEXT,
    stock INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    product_id INT,
    quantity INT,
    buyer_id TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    merchant_id INT,
    amount_cents BIGINT,
    fee_cents BIGINT,
    status TEXT,
    paid_at TIMESTAMP
);

CREATE TABLE settlements (
    id BIGSERIAL PRIMARY KEY,
    merchant_id INT,
    date DATE,
    gross_cents BIGINT,
    fee_cents BIGINT,
    net_cents BIGINT,
    txn_count INT,
    generated_at TIMESTAMP,
    unique_run_id TEXT,
    UNIQUE (merchant_id, date)
);

CREATE TABLE jobs (
    id TEXT PRIMARY KEY,
    status TEXT,
    progress INT default 0,
    processed INT default 0,
    total INT default 0,
    result_path TEXT,
    error TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);