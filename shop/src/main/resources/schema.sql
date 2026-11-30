CREATE TABLE IF NOT EXISTS product (
    id     BIGINT PRIMARY KEY,
    name   VARCHAR(120) NOT NULL,
    price  NUMERIC(10, 2) NOT NULL,
    stock  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT NOT NULL REFERENCES product (id),
    quantity    INTEGER NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT now()
);
