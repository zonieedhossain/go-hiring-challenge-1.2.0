CREATE TABLE IF NOT EXISTS product_categories (
                                    id BIGSERIAL PRIMARY KEY,
                                    code VARCHAR(32) NOT NULL UNIQUE,
                                    name VARCHAR(100) NOT NULL
);
