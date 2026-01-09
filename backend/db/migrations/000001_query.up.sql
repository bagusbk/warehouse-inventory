CREATE TABLE suppliers (
    supplierpk SERIAL PRIMARY KEY,
    suppliername VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP NULL,
    deleted_at TIMESTAMP NULL
);